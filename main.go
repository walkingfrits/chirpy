package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/walkingfrits/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	jwt            string
	polka          string
}

func main() {
	godotenv.Load(".env")
	jwt := os.Getenv("JWT")
	if jwt == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL must be set")
	}
	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("PLATFORM must be set")
	}
	polka := os.Getenv("POLKA_KEY")
	if polka == "" {
		log.Fatal("POLKA_KEY must be set")
	}
	db, errSQL := sql.Open("postgres", dbURL)
	if errSQL != nil {
		fmt.Println("Error connecting to database:", errSQL)
		return
	}
	databaseQueries := database.New(db)
	defer db.Close()

	const filepathRoot = "."
	const port = "8080"
	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		db:             databaseQueries,
		platform:       platform,
		jwt:            jwt,
		polka:          polka,
	}
	mux := http.NewServeMux()
	fsHandler := apiCfg.MiddlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot))))
	mux.Handle("/app/", fsHandler)

	mux.HandleFunc("GET /api/healthz", apiCfg.HandlerReadiness)

	mux.HandleFunc("GET /admin/metrics", apiCfg.HandlerMetrics)

	mux.HandleFunc("POST /admin/reset", apiCfg.HandlerReset)

	mux.HandleFunc("POST /api/chirps", apiCfg.HandlerChirpsCreate)

	mux.HandleFunc("GET /api/chirps", apiCfg.HandlerChirpsRetrieve)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.HandlerChirpsGet)

	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.HandlerDeleteChrip)

	mux.HandleFunc("POST /api/users", apiCfg.HandlerUserCreate)

	mux.HandleFunc("PUT /api/users", apiCfg.HandlerCredentials)

	mux.HandleFunc("POST /api/login", apiCfg.HandlerLogin)

	mux.HandleFunc("POST /api/refresh", apiCfg.HandlerRefresh)

	mux.HandleFunc("POST /api/revoke", apiCfg.HandlerRevoke)

	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.HandlerUpgradePremium)

	server := http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
