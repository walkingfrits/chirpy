package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
)

func (cfg *apiConfig) HandlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type User struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Email     string    `json:"email"`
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

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	rspBody, _ := json.Marshal(User{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt, Email: user.Email})
	w.Write(rspBody)
}
