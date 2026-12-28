package main

import (
	"encoding/json"
	"net/http"
)

func (cfg *apiConfig) HandlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		rspBody, _ := json.Marshal(map[string]string{"error": "Reset is only allowed in dev mode"})
		http.Error(w, string(rspBody), http.StatusForbidden)
		w.Header().Set("Content-Type", "application/json")
		return
	}
	cfg.fileserverHits.Store(0)
	err := cfg.db.ResetDatabase(r.Context())
	if err != nil {
		rspBody, _ := json.Marshal(map[string]string{"error": "Failed to reset database"})
		http.Error(w, string(rspBody), http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	rspBody, _ := json.Marshal(map[string]string{"message": "Database reset successfully"})
	w.Write(rspBody)
}
