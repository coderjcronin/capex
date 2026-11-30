package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/coderjcronin/capex/internal/database"
)

// SquareWebhookEvent represents the outer Square webhook envelope
type squareWebhookEvent struct {
	EventID string `json:"event_id"`
	Type    string `json:"type"`
	Data    struct {
		ID     string          `json:"id"`
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

type squareOrder struct {
	ID        string            `json:"id"`
	State     string            `json:"state"`
	Note      string            `json:"note"`
	Metadata  map[string]string `json:"metadata"`
	CreatedAt time.Time         `json:"created_at"`
	LineItems []struct {
		Name          string `json:"name"`
		VariationName string `json:"variation_name"`
		Note          string `json:"note"`
		Quantity      string `json:"quantity"`
		Modifiers     []struct {
			Name string `json:"name"`
		} `json:"modifiers"`
		TotalMoney struct {
			Amount int64 `json:"amount"`
		} `json:"total_money"`
	} `json:"line_items"`
	Tenders []struct {
		CustomerID string `json:"customer_id"`
	} `json:"tenders"`
}

type squarePayment struct {
	ID                string    `json:"id"`
	OrderID           string    `json:"order_id"`
	Status            string    `json:"status"`
	BuyerEmailAddress string    `json:"buyer_email_address"`
	CreatedAt         time.Time `json:"created_at"`
}

// verifySquareSignature validates the x-square-hmacsha256-signature header
func verifySquareSignature(signatureHeader, signatureKey, notificationURL string, rawBody []byte) bool {
	if signatureKey == "" || signatureHeader == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(signatureKey))
	mac.Write([]byte(notificationURL))
	mac.Write(rawBody)
	expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signatureHeader), []byte(expectedSig))
}

// parseTicketTier normalizes Square item names into capex ticket tiers
func parseTicketTier(itemName string) (string, bool) {
	lower := strings.ToLower(itemName)
	switch {
	case strings.Contains(lower, "demo"):
		return "demo", true
	case strings.Contains(lower, "play"):
		return "play", true
	case strings.Contains(lower, "full"):
		return "full", true
	case strings.Contains(lower, "volunteer"):
		return "volunteer", true
	default:
		return "", false
	}
}

func (cfg *apiConfig) handlerSquareWebhook(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	sigHeader := r.Header.Get("x-square-hmacsha256-signature")
	if !verifySquareSignature(sigHeader, cfg.squareSigKey, cfg.squareWebhookURL, rawBody) {
		respondWithError(w, http.StatusUnauthorized, "Invalid Square webhook signature")
		return
	}

	var event squareWebhookEvent
	if err := json.Unmarshal(rawBody, &event); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid webhook JSON")
		return
	}

	switch event.Type {
	case "order.updated":
		var wrapper struct {
			Order squareOrder `json:"order"`
		}
		if err := json.Unmarshal(event.Data.Object, &wrapper); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid order payload")
			return
		}
		if wrapper.Order.State != "COMPLETED" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Atomically claim event_id + order_id; skip if already processed
		if _, err := cfg.db.ClaimSquareWebhook(r.Context(), database.ClaimSquareWebhookParams{
			EventID:       event.EventID,
			EventType:     event.Type,
			SquareOrderID: wrapper.Order.ID,
		}); err != nil {
			log.Printf("Duplicate Square webhook skipped (event=%s, order=%s)", event.EventID, wrapper.Order.ID)
			w.WriteHeader(http.StatusOK)
			return
		}

		if err := cfg.processSquareOrder(r, wrapper.Order, ""); err != nil {
			// Release claim if processing failed so Square's retry can re-attempt
			_ = cfg.db.DeleteProcessedWebhook(r.Context(), event.EventID)
			log.Printf("Square order processing error: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to process order")
			return
		}

	case "payment.created":
		var wrapper struct {
			Payment squarePayment `json:"payment"`
		}
		if err := json.Unmarshal(event.Data.Object, &wrapper); err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid payment payload")
			return
		}
		if wrapper.Payment.Status != "COMPLETED" || wrapper.Payment.OrderID == "" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Atomically claim event_id + order_id; skip if order.updated already handled this order
		if _, err := cfg.db.ClaimSquareWebhook(r.Context(), database.ClaimSquareWebhookParams{
			EventID:       event.EventID,
			EventType:     event.Type,
			SquareOrderID: wrapper.Payment.OrderID,
		}); err != nil {
			log.Printf("Duplicate Square payment webhook skipped (event=%s, order=%s)", event.EventID, wrapper.Payment.OrderID)
			w.WriteHeader(http.StatusOK)
			return
		}

		order, err := cfg.fetchSquareOrder(wrapper.Payment.OrderID)
		if err != nil {
			_ = cfg.db.DeleteProcessedWebhook(r.Context(), event.EventID)
			log.Printf("Failed to fetch Square order %s: %v", wrapper.Payment.OrderID, err)
			respondWithError(w, http.StatusBadGateway, "Failed to fetch order from Square")
			return
		}

		if err := cfg.processSquareOrder(r, *order, wrapper.Payment.BuyerEmailAddress); err != nil {
			_ = cfg.db.DeleteProcessedWebhook(r.Context(), event.EventID)
			log.Printf("Square payment order processing error: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to process payment order")
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) fetchSquareOrder(orderID string) (*squareOrder, error) {
	url := fmt.Sprintf("https://connect.squareup.com/v2/orders/%s", orderID)
	req, err := http.NewRequest("GET", url, bytes.NewBuffer(nil))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.squareAccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Order squareOrder `json:"order"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result.Order, nil
}

// isDuesItem checks whether a Square line item represents annual contributor dues
func isDuesItem(itemName string) bool {
	lower := strings.ToLower(itemName)
	return strings.Contains(lower, "dues") || strings.Contains(lower, "membership")
}

// fetchSquareCustomer retrieves buyer email and name when order.updated only provides customer_id
func (cfg *apiConfig) fetchSquareCustomer(customerID string) (email, fullName string, err error) {
	if customerID == "" {
		return "", "", fmt.Errorf("empty customer ID")
	}
	url := fmt.Sprintf("https://connect.squareup.com/v2/customers/%s", customerID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.squareAccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var result struct {
		Customer struct {
			EmailAddress string `json:"email_address"`
			GivenName    string `json:"given_name"`
			FamilyName   string `json:"family_name"`
		} `json:"customer"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", err
	}
	name := strings.TrimSpace(result.Customer.GivenName + " " + result.Customer.FamilyName)
	return result.Customer.EmailAddress, name, nil
}

var contributorNumRegex = regexp.MustCompile(`(?i)(?:contributor|member|id|#)\s*[:#-]?\s*(\d+)`)

// extractContributorID scans order metadata, notes, and line item modifiers/notes for a contributor number
func extractContributorID(order squareOrder) (int32, bool) {
	// 1. Check explicit metadata keys first (if passed via custom checkout/API)
	for _, key := range []string{"contributor_id", "contributor_number", "member_id"} {
		if val, ok := order.Metadata[key]; ok {
			if id, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && id > 0 {
				return int32(id), true
			}
		}
	}

	// 2. Scan order note, line item notes, and text modifiers (e.g., "Contributor #: 42" or "#42")
	var candidates []string
	candidates = append(candidates, order.Note)
	for _, item := range order.LineItems {
		candidates = append(candidates, item.Note)
		for _, mod := range item.Modifiers {
			candidates = append(candidates, mod.Name)
		}
	}

	for _, text := range candidates {
		if text == "" {
			continue
		}
		// If the entire field is just digits (e.g., a dedicated "Contributor Number" text modifier)
		trimmed := strings.TrimPrefix(strings.TrimSpace(text), "#")
		if id, err := strconv.Atoi(trimmed); err == nil && id > 0 {
			return int32(id), true
		}
		// Otherwise look for patterns like "Contributor 42", "Member #42", or "#42"
		if matches := contributorNumRegex.FindStringSubmatch(text); len(matches) == 2 {
			if id, err := strconv.Atoi(matches[1]); err == nil && id > 0 {
				return int32(id), true
			}
		}
	}

	return 0, false
}

func (cfg *apiConfig) processSquareOrder(r *http.Request, order squareOrder, buyerEmail string) error {
	ctx := r.Context()

	// 1. Resolve buyer email & name from Square Customer if not already provided by payment.created
	var buyerName string
	if buyerEmail == "" {
		for _, tender := range order.Tenders {
			if tender.CustomerID != "" {
				if email, name, err := cfg.fetchSquareCustomer(tender.CustomerID); err == nil && email != "" {
					buyerEmail = email
					buyerName = name
					break
				}
			}
		}
	}

	// 2. Match buyer to an existing Contributor by Contributor Number first, then fallback to Email
	var contrib *database.Contributor
	if parsedID, ok := extractContributorID(order); ok {
		if c, err := cfg.db.GetContributorByID(ctx, parsedID); err == nil {
			contrib = &c
			log.Printf("Matched Square order %s to contributor #%d via order text/modifier", order.ID, c.ID)
		} else {
			log.Printf("Square order %s referenced unknown contributor #%d; falling back to email lookup", order.ID, parsedID)
		}
	}

	if contrib == nil && buyerEmail != "" {
		if c, err := cfg.db.GetContributorByEmail(ctx, buyerEmail); err == nil {
			contrib = &c
		}
	}

	// Check banlist against matched contributor's record AND the Square checkout email/name
	banEmail := buyerEmail
	banName := buyerName
	if contrib != nil {
		if banEmail == "" {
			banEmail = contrib.Email
		}
		if banName == "" {
			banName = contrib.Name
		}
	}
	if banEmail != "" || banName != "" {
		if banned, _ := cfg.db.CheckIfBanned(ctx, database.CheckIfBannedParams{
			Email: banEmail,
			Name:  banName,
		}); banned {
			log.Printf("ALERT: Banned individual (%s / %s) placed Square order %s", banEmail, banName, order.ID)
		}
	}

	// 3. Process any Annual Dues line items first
	paidYear := int32(order.CreatedAt.Year())
	for _, item := range order.LineItems {
		if !isDuesItem(item.Name) {
			continue
		}

		if contrib != nil {
			updated, err := cfg.db.UpdateContributorDuesYear(ctx, database.UpdateContributorDuesYearParams{
				ID:           contrib.ID,
				DuesPaidYear: paidYear,
			})
			if err != nil {
				return fmt.Errorf("failed to update dues year for contributor %d: %w", contrib.ID, err)
			}
			contrib = &updated
			log.Printf("Updated contributor #%d (%s) dues_paid_year to %d", updated.ID, updated.Email, paidYear)
		} else if buyerEmail != "" {
			if buyerName == "" {
				buyerName = buyerEmail // Fallback if Square customer has no name on file
			}
			created, err := cfg.db.CreatePendingContributorFromSquare(ctx, database.CreatePendingContributorFromSquareParams{
				Name:         buyerName,
				Email:        buyerEmail,
				DuesPaidYear: paidYear,
			})
			if err != nil {
				return fmt.Errorf("failed to create contributor from Square dues order %s: %w", order.ID, err)
			}
			contrib = &created
			log.Printf("Created pending contributor #%d (%s) with dues_paid_year=%d", created.ID, created.Email, paidYear)
		} else {
			log.Printf("WARNING: Square order %s included dues (%s) but had no buyer email", order.ID, item.Name)
		}
	}

	// 4. Process any Event Ticket line items in the same order
	var hasTicketItems bool
	for _, item := range order.LineItems {
		if _, ok := parseTicketTier(item.Name); ok {
			hasTicketItems = true
			break
		}
	}
	if !hasTicketItems {
		return nil // Order was dues-only; no event lookup needed
	}

	targetEvent, err := cfg.db.GetUpcomingEventByDate(ctx, order.CreatedAt)
	if err != nil {
		return fmt.Errorf("no upcoming event found for ticket order %s: %w", order.ID, err)
	}

	var contribID sql.NullInt32
	if contrib != nil {
		contribID = sql.NullInt32{Int32: contrib.ID, Valid: true}
	}
	isPrePurchase := order.CreatedAt.Before(targetEvent.Eventdate.Truncate(24 * time.Hour))

	for _, item := range order.LineItems {
		tier, ok := parseTicketTier(item.Name)
		if !ok {
			continue
		}

		isGuest := strings.Contains(strings.ToLower(item.VariationName), "guest")
		note := fmt.Sprintf("Square Order %s (%s - %s)", order.ID, item.Name, item.VariationName)

		if _, err := cfg.db.CreateSquareTicket(ctx, database.CreateSquareTicketParams{
			EventID:         targetEvent.ID,
			ContributorID:   contribID,
			TicketTier:      tier,
			PrePurchased:    isPrePurchase,
			SquareOrderID:   sql.NullString{String: order.ID, Valid: true},
			AmountPaidCents: int32(item.TotalMoney.Amount),
			IsGuest:         isGuest,
			BuyerEmail:      sql.NullString{String: buyerEmail, Valid: buyerEmail != ""},
			Notes:           sql.NullString{String: note, Valid: true},
		}); err != nil {
			log.Printf("Failed ticket insert for order %s: %v", order.ID, err)
		}
	}

	return nil
}
