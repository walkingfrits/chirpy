package main

import (
	"net/http"
	"time"

	"github.com/walkingfrits/chirpy/internal/auth"
)

func (cfg *apiConfig) HandlerRefresh(w http.ResponseWriter, r *http.Request) {

	type response struct {
		Token string `json:"token"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token", err)
		return
	}
	uuid, err := cfg.db.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token", err)
		return
	}

	jwt, err := auth.MakeJWT(uuid, cfg.jwt, time.Second*time.Duration(3600))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "No Bearer token", err)
		return
	}

	payload := response{
		Token: jwt,
	}

	respondWithJSON(w, 200, payload)

}
