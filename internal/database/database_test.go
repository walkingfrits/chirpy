package database

import (
	"fmt"
	"net/http"
	"testing"
)

const urlBase = "http://localhost:8080"

func TestConnection(t *testing.T) {
	requestUrl := urlBase + "/api/chirps"
	_, err := http.Get(requestUrl)
	if err != nil {
		fmt.Printf("Error: %v", err)
	}
	fmt.Println(http.StatusOK)
}
