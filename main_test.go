package main

import (
	"fmt"
	"net/http"
	"testing"
)

const urlBase = "http://localhost:8080"

func TestReadiness(t *testing.T) {
	requestUrl := urlBase + "/api/healtz"
	_, err := http.Get(requestUrl)
	if err != nil {
		fmt.Printf("Error: %v", err)
	}
	fmt.Println("Server is running")
}

func TestReset(t *testing.T) {
	requestUrl := urlBase + "/admin/reset"
	_, err := http.Post(requestUrl, "", nil)
	if err != nil {
		fmt.Printf("Error: %v", err)
	}
	fmt.Println("Server reset")
}

/*
func TestCreateUser(t *testing.T) {
	email1 := "email@example.local"
	password1 := "admin"

	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	payload := parameters{
		Email:    email1,
		Password: password1,
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          payload.Email,
		HashedPassword: hashedPassword,
	})

}
*/
