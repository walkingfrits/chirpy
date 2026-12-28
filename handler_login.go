package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

func (cfg *apiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int64  `json:"expires_in_seconds"`
	}
	type User struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
	}

	var params parameters
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&params)
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Something went wrong"})
		http.Error(w, string(rspBody), http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	if params.ExpiresInSeconds > 3600 {
		params.ExpiresInSeconds = 3600
	} else if params.ExpiresInSeconds <= 0 {
		params.ExpiresInSeconds = 3600
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Invalid email or password"})
		http.Error(w, string(rspBody), http.StatusUnauthorized)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil || !match {
		rspBody, _ := json.Marshal(map[string]string{"error": "Invalid email or password"})
		http.Error(w, string(rspBody), http.StatusUnauthorized)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	jwt, err := auth.MakeJWT(user.ID, cfg.jwt, time.Second*time.Duration(params.ExpiresInSeconds))
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Invalid email or password"})
		http.Error(w, string(rspBody), http.StatusUnauthorized)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	refreshToken := auth.MakeRefreshToken()

	_, err = cfg.db.CreateToken(r.Context(), database.CreateTokenParams{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24 * 60),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't save refresh token", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	rspBody, _ := json.Marshal(User{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt, Email: user.Email, IsChirpyRed: user.IsChirpyRed, Token: jwt, RefreshToken: refreshToken})
	w.Write(rspBody)
}
