package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

func (cfg *apiConfig) HandlerUpgradePremium(w http.ResponseWriter, r *http.Request) {
	type Request struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	fmt.Printf("Key: %s\n", apiKey)
	if err != nil {
		respondWithError(w, 401, "error", err)
	}
	if apiKey != cfg.polka {
		respondWithError(w, 401, "APIKey does not match", err)
	}

	var req Request
	decoder := json.NewDecoder(r.Body)
	errDec := decoder.Decode(&req)
	if errDec != nil {
		respondWithError(w, 500, "Could not decode body", errDec)
		return
	}

	if req.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}

	errUp := cfg.db.UpdateChirpyRedByID(r.Context(), database.UpdateChirpyRedByIDParams{
		ID:          req.Data.UserID,
		IsChirpyRed: true,
	})

	if errUp != nil {
		respondWithError(w, 404, "User not found", err)
	}
	respondWithJSON(w, 204, nil)

}
