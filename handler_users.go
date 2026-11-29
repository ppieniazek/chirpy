package main

import (
	"encoding/json/v2"
	"net/http"

	"github.com/ppieniazek/chirpy/internal/auth"
	"github.com/ppieniazek/chirpy/internal/database"
)

func (cfg *apiConfig) createUserHandler(w http.ResponseWriter, r *http.Request) {
	var userParams struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	err := json.UnmarshalRead(r.Body, &userParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}
	if userParams.Email == "" || userParams.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid payload ('email' or 'password' missing)", nil)
		return
	}

	hashedPassword, err := auth.HashPassword(userParams.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash the password", err)
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		HashedPassword: hashedPassword,
		Email:          userParams.Email,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create user", err)
		return
	}

	respondWithJSON(w, http.StatusCreated, user)
}

func (cfg *apiConfig) userLoginHandler(w http.ResponseWriter, r *http.Request) {
	var userParams struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	err := json.UnmarshalRead(r.Body, &userParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters", err)
		return
	}
	if userParams.Email == "" || userParams.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid payload ('email' or 'password' missing)", nil)
		return
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), userParams.Email)
	if err != nil {
		respondUnauthorized(w, err)
		return
	}
	match, err := auth.CheckPasswordHash(userParams.Password, user.HashedPassword)
	if err != nil || !match {
		respondUnauthorized(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

func respondUnauthorized(w http.ResponseWriter, err error) {
	respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
}
