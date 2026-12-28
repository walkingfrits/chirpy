package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

func (cfg *apiConfig) HandlerCredentials(w http.ResponseWriter, r *http.Request) {

	type Request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	type User struct {
		ID          uuid.UUID `json:"id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token", err)
		return
	}

	uuid, err := auth.ValidateJWT(token, cfg.jwt)
	if err != nil {
		respondWithError(w, 401, "malformed access token", err)
		return
	}

	var req Request
	decoder := json.NewDecoder(r.Body)
	errDec := decoder.Decode(&req)
	if errDec != nil {
		respondWithError(w, 500, "Could not decode body", errDec)
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to hash password"})
		http.Error(w, string(rspBody), http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	errUp := cfg.db.UpdateCredentials(r.Context(), database.UpdateCredentialsParams{
		Email:          req.Email,
		HashedPassword: hashedPassword,
		ID:             uuid,
	})
	if errUp != nil {
		respondWithError(w, 500, "Updatitng credentials failed", errUp)
		return
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		respondWithError(w, 500, "Updatitng credentials failed", err)
		return
	}

	payload := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, 200, payload)

}
