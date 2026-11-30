package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/coderjcronin/capex/internal/database"
	"github.com/go-chi/chi/v5"
)

type contributorRequest struct {
	Cstatus       int32      `json:"c_status"`
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	Fetname       *string    `json:"fetname"`
	FetlifeUrl    *string    `json:"fetlife_url"`
	Scenename     *string    `json:"scenename"`
	Streetaddress *string    `json:"street_address"`
	Phone         *string    `json:"phone"`
	Joindate      *time.Time `json:"join_date"`
	Idverified    *bool      `json:"id_verified"`
	DuesPaidYear  int32      `json:"dues_paid_year"`
	NdaSignedYear int32      `json:"nda_signed_year"`
	Adminnote     *string    `json:"admin_note"`
}

func (cfg *apiConfig) handlerCreateContributor(w http.ResponseWriter, r *http.Request) {
	var req contributorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	contributor, err := cfg.db.CreateContributor(r.Context(), database.CreateContributorParams{
		Cstatus:       req.Cstatus,
		Name:          req.Name,
		Email:         req.Email,
		Fetname:       toNullString(req.Fetname),
		FetlifeUrl:    toNullString(req.FetlifeUrl),
		Scenename:     toNullString(req.Scenename),
		Streetaddress: toNullString(req.Streetaddress),
		Phone:         toNullString(req.Phone),
		Joindate:      toNullTime(req.Joindate),
		Idverified:    toNullBool(req.Idverified),
		DuesPaidYear:  req.DuesPaidYear,
		NdaSignedYear: req.NdaSignedYear,
		Adminnote:     toNullString(req.Adminnote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create contributor: "+err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, contributor)
}

func (cfg *apiConfig) handlerListAllContributors(w http.ResponseWriter, r *http.Request) {
	contributors, err := cfg.db.ListAllContributors(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to list contributors")
		return
	}
	respondWithJSON(w, http.StatusOK, contributors)
}

func (cfg *apiConfig) handlerListActiveContributors(w http.ResponseWriter, r *http.Request) {
	contributors, err := cfg.db.ListActiveContributors(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch active contributors")
		return
	}
	respondWithJSON(w, http.StatusOK, contributors)
}

func (cfg *apiConfig) handlerGetContributor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid contributor ID")
		return
	}

	contributor, err := cfg.db.GetContributorByID(r.Context(), int32(id))
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Contributor not found")
		return
	}
	respondWithJSON(w, http.StatusOK, contributor)
}

func (cfg *apiConfig) handlerUpdateContributor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid contributor ID")
		return
	}

	var req contributorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	contributor, err := cfg.db.UpdateContributor(r.Context(), database.UpdateContributorParams{
		ID:            int32(id),
		Cstatus:       req.Cstatus,
		Name:          req.Name,
		Email:         req.Email,
		Fetname:       toNullString(req.Fetname),
		FetlifeUrl:    toNullString(req.FetlifeUrl),
		Scenename:     toNullString(req.Scenename),
		Streetaddress: toNullString(req.Streetaddress),
		Phone:         toNullString(req.Phone),
		Joindate:      toNullTime(req.Joindate),
		Idverified:    toNullBool(req.Idverified),
		DuesPaidYear:  req.DuesPaidYear,
		NdaSignedYear: req.NdaSignedYear,
		Adminnote:     toNullString(req.Adminnote),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update contributor: "+err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, contributor)
}

func (cfg *apiConfig) handlerDeleteContributor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid contributor ID")
		return
	}

	if err := cfg.db.DeleteContributor(r.Context(), int32(id)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete contributor")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
