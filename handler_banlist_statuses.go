package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/coderjcronin/capex/internal/database"
	"github.com/go-chi/chi/v5"
)

type banlistRequest struct {
	ID            int32      `json:"id"`
	Name          string     `json:"name"`
	Email         *string    `json:"email"`
	Fetname       *string    `json:"fetname"`
	Reason        string     `json:"reason"`
	ContributorID *int32     `json:"contributor_id"`
	EffectiveAt   time.Time  `json:"effective_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	AdminNote     *string    `json:"admin_note"`
}

func (cfg *apiConfig) handlerCreateBan(w http.ResponseWriter, r *http.Request) {
	var req banlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	ban, err := cfg.db.CreateBanlistEntry(r.Context(), database.CreateBanlistEntryParams{
		ID:            req.ID,
		Name:          req.Name,
		Email:         toNullString(req.Email),
		Fetname:       toNullString(req.Fetname),
		Reason:        req.Reason,
		ContributorID: toNullInt32(req.ContributorID),
		EffectiveAt:   req.EffectiveAt,
		ExpiresAt:     toNullTime(req.ExpiresAt),
		AdminNote:     toNullString(req.AdminNote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create ban entry: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, ban)
}

func (cfg *apiConfig) handlerListActiveBans(w http.ResponseWriter, r *http.Request) {
	bans, err := cfg.db.ListActiveBanlistEntries(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch active bans")
		return
	}
	respondWithJSON(w, http.StatusOK, bans)
}

func (cfg *apiConfig) handlerUpdateBan(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ban ID")
		return
	}

	var req banlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	ban, err := cfg.db.UpdateBanlistEntry(r.Context(), database.UpdateBanlistEntryParams{
		ID:            int32(id),
		Name:          req.Name,
		Email:         toNullString(req.Email),
		Fetname:       toNullString(req.Fetname),
		Reason:        req.Reason,
		ContributorID: toNullInt32(req.ContributorID),
		EffectiveAt:   req.EffectiveAt,
		ExpiresAt:     toNullTime(req.ExpiresAt),
		AdminNote:     toNullString(req.AdminNote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update ban entry: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, ban)
}

func (cfg *apiConfig) handlerDeleteBan(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ban ID")
		return
	}

	if err := cfg.db.DeleteBanlistEntry(r.Context(), int32(id)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete ban entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type statusRequest struct {
	ID          int32   `json:"id"`
	Displayname string  `json:"display_name"`
	Shortname   string  `json:"short_name"`
	Description *string `json:"description"`
}

func (cfg *apiConfig) handlerCreateStatus(w http.ResponseWriter, r *http.Request) {
	var req statusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	status, err := cfg.db.CreateStatus(r.Context(), database.CreateStatusParams{
		ID:          req.ID,
		Displayname: req.Displayname,
		Shortname:   req.Shortname,
		Description: toNullString(req.Description),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create status: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, status)
}

func (cfg *apiConfig) handlerListStatuses(w http.ResponseWriter, r *http.Request) {
	statuses, err := cfg.db.ListStatuses(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch statuses")
		return
	}
	respondWithJSON(w, http.StatusOK, statuses)
}
