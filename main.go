package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/walkingfrits/chirpy/internal/auth"
	"github.com/walkingfrits/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	database       database.Queries
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func profanityFilter(body string) string {
	swearwords := []string{"kerfuffle", "sharbert", "fornax"}
	bodyMap := strings.Split(body, " ")
	for _, word := range swearwords {
		for i, w := range bodyMap {
			if strings.ToLower(w) == word {
				bodyMap[i] = "****"
			}
		}
	}
	return strings.Join(bodyMap, " ")
}

func main() {
	godotenv.Load(".env")
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	db, errSQL := sql.Open("postgres", dbURL)
	if errSQL != nil {
		fmt.Println("Error connecting to database:", errSQL)
		return
	}
	databaseQueries := database.New(db)
	defer db.Close()

	cfg := &apiConfig{}
	mux := http.NewServeMux()
	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir("./")))))
	mux.Handle("/app/assets/", cfg.middlewareMetricsInc(http.StripPrefix("/app/assets/", http.FileServer(http.Dir("./assets/")))))

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf("<html><body><h1>Welcome, Chirpy Admin</h1><p>Chirpy has been visited %d times!</p></body></html>", cfg.fileserverHits.Load())))
	})

	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		if platform != "dev" {
			rspBody, _ := json.Marshal(map[string]string{"error": "Reset is only allowed in dev mode"})
			http.Error(w, string(rspBody), http.StatusForbidden)
			w.Header().Set("Content-Type", "application/json")
			return
		}
		databaseQueries := database.New(db)
		err := databaseQueries.ResetDatabase(r.Context())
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
	})

	mux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		type parameters struct {
			Body   string    `json:"body"`
			UserID uuid.UUID `json:"user_id"`
		}
		type Chirp struct {
			ID        uuid.UUID `json:"id"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
			Body      string    `json:"body"`
			UserID    uuid.UUID `json:"user_id"`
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

		if len(params.Body) > 140 {
			rspBody, _ := json.Marshal(map[string]string{"error": "Chirp is too long"})
			http.Error(w, string(rspBody), http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")
			return
		}
		databaseQueries := database.New(db)
		chirp, err := databaseQueries.CreateChirp(r.Context(), database.CreateChirpParams{
			Body:   params.Body,
			UserID: params.UserID,
		})

		if err != nil {
			rspBody, _ := json.Marshal(map[string]string{"error": "Failed to create chirp"})
			http.Error(w, string(rspBody), http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		rspBody, _ := json.Marshal(Chirp{ID: chirp.ID, CreatedAt: chirp.CreatedAt, UpdatedAt: chirp.UpdatedAt, Body: profanityFilter(params.Body), UserID: params.UserID})
		w.Write(rspBody)
	})

	mux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		type Chirp struct {
			ID        uuid.UUID `json:"id"`
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
			Body      string    `json:"body"`
			UserID    uuid.UUID `json:"user_id"`
		}
		databaseQueries := database.New(db)
		chirps, err := databaseQueries.GetChirps(r.Context())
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
	})

	mux.HandleFunc("GET /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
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
		databaseQueries := database.New(db)
		chirp, err := databaseQueries.GetChirpById(r.Context(), chirpID)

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
	})
	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		// Handle user creation

		type parameters struct {
			Password string `json:"password"`
			Email    string `json:"email"`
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

		hashedPassword, err := auth.HashPassword(params.Password)
		if err != nil {
			rspBody, _ := json.Marshal(map[string]string{"error": "Failed to hash password"})
			http.Error(w, string(rspBody), http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")
			return
		}

		user, err := databaseQueries.CreateUser(r.Context(), database.CreateUserParams{
			Email:          params.Email,
			HashedPassword: hashedPassword,
		})
		fmt.Println(err)

		if err != nil {
			rspBody, _ := json.Marshal(map[string]string{"error": "Failed to create user"})
			http.Error(w, string(rspBody), http.StatusInternalServerError)
			w.Header().Set("Content-Type", "application/json")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		rspBody, _ := json.Marshal(User{ID: user.ID, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt, Email: user.Email})
		w.Write(rspBody)
	})

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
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

		user, err := databaseQueries.GetUserByEmail(r.Context(), params.Email)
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
	})

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
