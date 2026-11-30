package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/coderjcronin/capex/internal/database"
	"github.com/go-chi/chi/v5"
)

type eventRequest struct {
	ID               int32     `json:"id"`
	Eventname        string    `json:"event_name"`
	Eventdescription *string   `json:"event_description"`
	Eventdate        time.Time `json:"event_date"`
	Eventlocation    string    `json:"event_location"`
	Adminnote        *string   `json:"admin_note"`
}

type ticketRequest struct {
	ContributorID   int32   `json:"contributor_id"`
	TicketTier      string  `json:"ticket_tier"` // "demo", "play", "full", "volunteer"
	PrePurchased    bool    `json:"pre_purchased"`
	SquareOrderID   *string `json:"square_order_id"`
	AmountPaidCents int32   `json:"amount_paid_cents"`
	Notes           *string `json:"notes"`
}

func (cfg *apiConfig) handlerCreateEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	event, err := cfg.db.CreateEvent(r.Context(), database.CreateEventParams{
		ID:               req.ID,
		Eventname:        req.Eventname,
		Eventdescription: toNullString(req.Eventdescription),
		Eventdate:        req.Eventdate,
		Eventlocation:    req.Eventlocation,
		Adminnote:        toNullString(req.Adminnote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create event: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, event)
}

func (cfg *apiConfig) handlerListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := cfg.db.ListEvents(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list events")
		return
	}
	respondWithJSON(w, http.StatusOK, events)
}

func (cfg *apiConfig) handlerGetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	event, err := cfg.db.GetEventByID(r.Context(), int32(id))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Event not found")
		return
	}
	respondWithJSON(w, http.StatusOK, event)
}

func (cfg *apiConfig) handlerUpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	var req eventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	event, err := cfg.db.UpdateEvent(r.Context(), database.UpdateEventParams{
		ID:               int32(id),
		Eventname:        req.Eventname,
		Eventdescription: toNullString(req.Eventdescription),
		Eventdate:        req.Eventdate,
		Eventlocation:    req.Eventlocation,
		Adminnote:        toNullString(req.Adminnote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update event: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, event)
}

func (cfg *apiConfig) handlerDeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	if err := cfg.db.DeleteEvent(r.Context(), int32(id)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete event")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (cfg *apiConfig) handlerUpsertEventTicket(w http.ResponseWriter, r *http.Request) {
	eventID, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	var req ticketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	ticket, err := cfg.db.UpsertEventTicket(r.Context(), database.UpsertEventTicketParams{
		EventID:         int32(eventID),
		ContributorID:   req.ContributorID,
		TicketTier:      req.TicketTier,
		PrePurchased:    req.PrePurchased,
		SquareOrderID:   toNullString(req.SquareOrderID),
		AmountPaidCents: req.AmountPaidCents,
		Notes:           toNullString(req.Notes),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to save event ticket: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, ticket)
}

func (cfg *apiConfig) handlerListEventRoster(w http.ResponseWriter, r *http.Request) {
	eventID, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	roster, err := cfg.db.ListEventRoster(r.Context(), int32(eventID))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch event roster")
		return
	}
	respondWithJSON(w, http.StatusOK, roster)
}

func (cfg *apiConfig) handlerCheckInContributor(w http.ResponseWriter, r *http.Request) {
	eventID, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}
	contributorID, err := strconv.Atoi(chi.URLParam(r, "contributorID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid contributor ID")
		return
	}

	ticket, err := cfg.db.CheckInContributor(r.Context(), database.CheckInContributorParams{
		EventID:       int32(eventID),
		ContributorID: int32(contributorID),
	})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Ticket not found for contributor at this event")
		return
	}
	respondWithJSON(w, http.StatusOK, ticket)
}

func (cfg *apiConfig) handlerGetEventStats(w http.ResponseWriter, r *http.Request) {
	eventID, err := strconv.Atoi(chi.URLParam(r, "eventID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid event ID")
		return
	}

	stats, err := cfg.db.GetEventSummaryStats(r.Context(), int32(eventID))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Event not found")
		return
	}
	respondWithJSON(w, http.StatusOK, stats)
}
