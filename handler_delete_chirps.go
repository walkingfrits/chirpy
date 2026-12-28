package main

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

func (cfg *apiConfig) HandlerDeleteChrip(w http.ResponseWriter, r *http.Request) {

	type Chirp struct {
		ID     uuid.UUID `json:"id"`
		UserID uuid.UUID `json:"user_id"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "No Bearer token", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwt)
	if err != nil {
		respondWithError(w, 403, "malformed access token", err)
		return
	}

	chirpIDStr := strings.TrimPrefix(r.URL.Path, "/api/chirps/")
	chirpID, err := uuid.Parse(chirpIDStr)
	if err != nil {
		respondWithError(w, 404, "Chirp not found", err)
		return
	}

	chirp, err := cfg.db.GetChirpById(r.Context(), chirpID)
	if chirp.Body == "" {
		respondWithError(w, 404, "Chirp not found", nil)
	} else if chirp.UserID != userID {
		respondWithError(w, 403, "Chirp not yours", nil)
	}

	errDel := cfg.db.DeleteChirp(r.Context(), database.DeleteChirpParams{
		ID:     chirpID,
		UserID: userID,
	})
	if errDel != nil {
		respondWithError(w, 500, "Chirp not deleted", err)
	}
	respondWithJSON(w, 204, nil)

}
