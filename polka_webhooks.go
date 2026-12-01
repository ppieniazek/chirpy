package main

import (
	"database/sql"
	"encoding/json/v2"
	"errors"
	"net/http"
	"uuid"

	"github.com/ppieniazek/chirpy/internal/auth"
)

func (cfg *apiConfig) polkaWebhooksHandler(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	if apiKey != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "Invalid polkay api key", nil)
		return
	}

	var eventRequest struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}
	if err := json.UnmarshalRead(r.Body, &eventRequest); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}
	if eventRequest.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := cfg.db.UpgradeUser(r.Context(), eventRequest.Data.UserID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "User with that ID doesn't exist", err)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
