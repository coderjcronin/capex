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
	ID        string    `json:"id"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	LineItems []struct {
		Name          string `json:"name"`
		VariationName string `json:"variation_name"`
		Quantity      string `json:"quantity"`
		TotalMoney    struct {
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

func (cfg *apiConfig) processSquareOrder(r *http.Request, order squareOrder, buyerEmail string) error {
	ctx := r.Context()

	// 1. Find the active/next upcoming event matching the purchase date
	targetEvent, err := cfg.db.GetUpcomingEventByDate(ctx, order.CreatedAt)
	if err != nil {
		return fmt.Errorf("no upcoming event found for order %s: %w", order.ID, err)
	}

	// 2. Match buyer to an existing Contributor by email (if provided)
	var contribID sql.NullInt32
	if buyerEmail != "" {
		if c, err := cfg.db.GetContributorByEmail(ctx, buyerEmail); err == nil {
			contribID = sql.NullInt32{Int32: c.ID, Valid: true}
		}
		// Flag if buyer email is on the banlist
		if banned, _ := cfg.db.CheckIfBanned(ctx, database.CheckIfBannedParams{
			Email: buyerEmail,
			Name:  "",
		}); banned {
			log.Printf("ALERT: Banned email %s purchased Square order %s", buyerEmail, order.ID)
		}

	}

	// 3. Determine if purchase was pre-purchased (before event date) or on-site (same day)
	isPrePurchase := order.CreatedAt.Before(targetEvent.Eventdate.Truncate(24 * time.Hour))

	// 4. Loop through line items and record tickets
	for _, item := range order.LineItems {
		tier, ok := parseTicketTier(item.Name)
		if !ok {
			continue // Ignore non-ticket items (merch, water, etc.)
		}

		isGuest := strings.Contains(strings.ToLower(item.VariationName), "guest")
		note := fmt.Sprintf("Square Order %s (%s - %s)", order.ID, item.Name, item.VariationName)

		// If purchased on-site same day, mark checked_in_at immediately if desired, or leave nil for door scan
		_, err := cfg.db.CreateSquareTicket(ctx, database.CreateSquareTicketParams{
			EventID:         targetEvent.ID,
			ContributorID:   contribID,
			TicketTier:      tier,
			PrePurchased:    isPrePurchase,
			SquareOrderID:   sql.NullString{String: order.ID, Valid: true},
			AmountPaidCents: int32(item.TotalMoney.Amount),
			IsGuest:         isGuest,
			BuyerEmail:      sql.NullString{String: buyerEmail, Valid: buyerEmail != ""},
			Notes:           sql.NullString{String: note, Valid: true},
		})
		if err != nil {
			log.Printf("Skipped/failed ticket insert for order %s: %v", order.ID, err)
		}
	}
	return nil
}
