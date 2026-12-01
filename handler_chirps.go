package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"net/http"
	"sort"
	"strings"
	"uuid"

	"github.com/ppieniazek/chirpy/internal/auth"
	"github.com/ppieniazek/chirpy/internal/database"
)

func (cfg *apiConfig) createChirpHandler(w http.ResponseWriter, r *http.Request) {
	var chirpParams database.CreateChirpParams
	err := json.UnmarshalRead(r.Body, &chirpParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}
	if chirpParams.Body == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid payload ('body' missing)", nil)
		return
	}
	if len(chirpParams.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long (140 characters limit)", nil)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	jwtID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	chirpParams.UserID = jwtID

	bodyWords := strings.Split(chirpParams.Body, " ")
	for i, word := range bodyWords {
		switch strings.ToLower(word) {
		case "kerfuffle", "sharbert", "fornax":
			bodyWords[i] = "****"
		}
	}
	chirpParams.Body = strings.Join(bodyWords, " ")

	chirp, err := cfg.db.CreateChirp(r.Context(), chirpParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create chirp in the database", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, chirp)
}

func authorIDFromRequest(r *http.Request) (uuid.UUID, error) {
	authorIDString := r.URL.Query().Get("author_id")
	if authorIDString == "" {
		return uuid.Nil(), nil
	}
	authorID, err := uuid.Parse(authorIDString)
	if err != nil {
		return uuid.Nil(), err
	}
	return authorID, nil
}

func (cfg *apiConfig) listChirpsHandler(w http.ResponseWriter, r *http.Request) {
	authorID, err := authorIDFromRequest(r)
	sortDesc := r.URL.Query().Get("sort") == "desc"
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid author ID", err)
		return
	}

	var chirps []database.Chirp
	if authorID != uuid.Nil() {
		chirps, err = cfg.db.ListChirpsByAuthorID(r.Context(), authorID)
	} else {
		chirps, err = cfg.db.ListChirps(r.Context())
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Didn't find any chirps", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Couldn't get the chirps from the database", err)
		return
	}

	if sortDesc {
		sort.Slice(chirps, func(i, j int) bool { return chirps[i].CreatedAt.After(chirps[j].CreatedAt) })
	}

	respondWithJSON(w, http.StatusOK, chirps)
}

func (cfg *apiConfig) getChirpHandler(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't parse uuid from url", err)
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Chirp doesn't exist", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirp from the database", err)
		return
	}

	respondWithJSON(w, http.StatusOK, chirp)
}

func (cfg *apiConfig) deleteChirpHandler(w http.ResponseWriter, r *http.Request) {
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	chirpID, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	userID, err := auth.ValidateJWT(tokenString, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	chirp, err := cfg.db.GetChirp(r.Context(), chirpID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error(), err)
		return
	}
	if chirp.UserID != userID {
		respondWithError(w, http.StatusForbidden, "Chirp not owned by you", nil)
		return
	}

	if err := cfg.db.DeleteChirpByID(r.Context(), chirpID); err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
