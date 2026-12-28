package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (cfg *apiConfig) HandlerChirpsRetrieve(w http.ResponseWriter, r *http.Request) {
	type Chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	chirps, err := cfg.db.GetChirps(r.Context())
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to get chirps"})
		http.Error(w, string(rspBody), http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		return
	}
	var response []Chirp
	for _, chirp := range chirps {
		response = append(response, Chirp{ID: chirp.ID, CreatedAt: chirp.CreatedAt, UpdatedAt: chirp.UpdatedAt, Body: profanityFilter(chirp.Body), UserID: chirp.UserID})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	rspBody, _ := json.Marshal(response)
	w.Write(rspBody)
}

func (cfg *apiConfig) HandlerChirpsGet(w http.ResponseWriter, r *http.Request) {
	type Chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}
	chirpIDStr := strings.TrimPrefix(r.URL.Path, "/api/chirps/")
	chirpID, err := uuid.Parse(chirpIDStr)
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Invalid chirp ID"})
		http.Error(w, string(rspBody), http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		return
	}
	chirp, err := cfg.db.GetChirpById(r.Context(), chirpID)

	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to get chirp"})
		http.Error(w, string(rspBody), http.StatusNotFound)
		w.Header().Set("Content-Type", "application/json")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	rspBody, _ := json.Marshal(Chirp{ID: chirp.ID, CreatedAt: chirp.CreatedAt, UpdatedAt: chirp.UpdatedAt, Body: profanityFilter(chirp.Body), UserID: chirp.UserID})
	w.Write(rspBody)
}
