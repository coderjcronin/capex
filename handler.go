package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/coderjcronin/capex/internal/database"
	"github.com/go-chi/chi/v5"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	if code > 499 {
		log.Printf("Responding with 5XX error: %s", msg)
	}
	respondWithJSON(w, code, map[string]string{"error": msg})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal JSON response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)
}

// WordPress Roll Endpoint: GET /api/contributors/active
func (cfg *apiConfig) handlerListActiveContributors(w http.ResponseWriter, r *http.Request) {
	contributors, err := cfg.db.ListActiveContributors(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch active contributors")
		return
	}
	respondWithJSON(w, http.StatusOK, contributors)
}

// Event Check-In Endpoint: POST /api/events/{eventID}/checkin/{contributorID}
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

// Event Totals & Attendance Report: GET /api/events/{eventID}/stats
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
