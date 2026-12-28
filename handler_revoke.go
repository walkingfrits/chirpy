package main

import (
	"net/http"

	"github.com/walkingfrits/chirpy/internal/auth"
)

func (cfg *apiConfig) HandlerRevoke(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token", err)
		return
	}

	cfg.db.UpdateRevokeToken(r.Context(), token)

	respondWithJSON(w, 204, nil)
}
