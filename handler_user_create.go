package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

func (cfg *apiConfig) HandlerUserCreate(w http.ResponseWriter, r *http.Request) {
	// Handle user creation

	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}
	type User struct {
		ID          uuid.UUID `json:"id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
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

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to hash password"})
		http.Error(w, string(rspBody), http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPassword,
	})

	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to create user"})
		http.Error(w, string(rspBody), http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	rspBody, _ := json.Marshal(User{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt, Email: user.Email, IsChirpyRed: user.IsChirpyRed})
	w.Write(rspBody)
}
