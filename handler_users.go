package main

import (
	"encoding/json/v2"
	"net/http"
	"time"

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
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}
	match, err := auth.CheckPasswordHash(userParams.Password, user.HashedPassword)
	if err != nil || !match {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", err)
		return
	}

	token, err := auth.MakeJWT(user.ID, cfg.jwtSecret, auth.AccessTokenExpiration)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	if err := cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(auth.RefreshTokenExpiration),
	}); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't store refresh token in database", err)
		return
	}

	type loginResponse struct {
		database.User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
	}

	respondWithJSON(w, http.StatusOK, loginResponse{User: user, Token: token, RefreshToken: refreshToken})
}

func (cfg *apiConfig) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}

	var updateUserParams database.UpdateUserParams
	if err := json.UnmarshalRead(r.Body, &updateUserParams); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	updateUserParams.ID, err = auth.ValidateJWT(tokenString, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error(), err)
		return
	}
	updatedUser, err := cfg.db.UpdateUser(r.Context(), updateUserParams)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't update the user", err)
		return
	}

	respondWithJSON(w, http.StatusOK, updatedUser)
}
