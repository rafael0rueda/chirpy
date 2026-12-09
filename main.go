package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"rafael0rueda/chirpy/internal/database"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	database       *database.Queries
	platform       string
}

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	User_id   uuid.UUID `json:"user_id"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbURL := os.Getenv("DB_URL")

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Database conection error")
	}

	dbQueries := database.New(db)

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Fatal("Platform must be set")
	}

	apiCfg := apiConfig{
		fileserverHits: atomic.Int32{},
		database:       dbQueries,
		platform:       platform,
	}

	mux := http.NewServeMux()

	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)
	mux.HandleFunc("POST /api/validate_chirp", handlerJSON)
	mux.HandleFunc("POST /api/users", apiCfg.handlerUserCreate)
	mux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirps)
	mux.HandleFunc("GET /api/chirps", apiCfg.handlerGetAllChirpys)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.handlerGetChirpy)

	var srv http.Server
	srv.Addr = ":8080"
	srv.Handler = mux

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}

}

func (cfg *apiConfig) handlerUserCreate(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
	}
	type response struct {
		User
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error decoding messages: %v", err))
		return
	}

	user, err := cfg.database.CreateUser(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error could not created user: %v", err))
		return
	}

	respondWithJSON(w, http.StatusCreated, response{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
		},
	})
}

func (cfg *apiConfig) handlerCreateChirps(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body   string    `json:"body"`
		UserId uuid.UUID `json:"user_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error decoding messages: %v", err))
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	type response struct {
		Chirp
	}

	valid_body := cleanMessage(params.Body)

	dbArgs := database.CreateChirpsParams{
		Body:   valid_body,
		UserID: params.UserId,
	}

	chirp, err := cfg.database.CreateChirps(r.Context(), dbArgs)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("Error could not created chirp: %v", err))
	}

	payload := response{Chirp: Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		User_id:   chirp.UserID,
	}}

	respondWithJSON(w, http.StatusCreated, payload)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func writeText(w http.ResponseWriter, status int, body, contentType string) {
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.WriteHeader(status)
	if _, err := io.WriteString(w, body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	writeText(w, http.StatusOK, http.StatusText(http.StatusOK), "text/plain")
}

func (cfg *apiConfig) handlerMetrics(w http.ResponseWriter, r *http.Request) {
	writeText(w, http.StatusOK, fmt.Sprintf(`<html>
  		<body>
    		<h1>Welcome, Chirpy Admin</h1>
    		<p>Chirpy has been visited %d times!</p>
  		</body>
	</html>`,
		cfg.fileserverHits.Load()),
		"text/html")
}

func (cfg *apiConfig) handlerGetAllChirpys(w http.ResponseWriter, r *http.Request) {
	allChirps, err := cfg.database.GetAllChirps(r.Context())
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Fail to get info from database: "+err.Error(), "text/plain")
		return
	}

	var AllChirps []Chirp

	for _, chirp := range allChirps {
		var temp Chirp
		temp.ID = chirp.ID
		temp.CreatedAt = chirp.CreatedAt
		temp.UpdatedAt = chirp.UpdatedAt
		temp.Body = chirp.Body
		temp.User_id = chirp.UserID

		AllChirps = append(AllChirps, temp)
	}
	respondWithJSON(w, http.StatusOK, AllChirps)
}

func (cfg *apiConfig) handlerGetChirpy(w http.ResponseWriter, r *http.Request) {
	userId, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		writeText(w, http.StatusBadRequest, "Invalid user ID: "+err.Error(), "text/plain")
		return
	}
	chirp, err := cfg.database.GetChirps(r.Context(), userId)
	if err != nil {
		writeText(w, http.StatusNotFound, "Fail to get info from database: "+err.Error(), "text/plain")
		return
	}

	var find_chirp Chirp

	find_chirp.ID = chirp.ID
	find_chirp.CreatedAt = chirp.CreatedAt
	find_chirp.UpdatedAt = chirp.UpdatedAt
	find_chirp.Body = chirp.Body
	find_chirp.User_id = chirp.ID

	respondWithJSON(w, http.StatusOK, find_chirp)
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		writeText(w, http.StatusForbidden, "Reset not allowed", "text/plain")
		return
	}

	err := cfg.database.Reset(r.Context())
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Fail to reset the database: "+err.Error(), "text/plain")
		return
	}

	cfg.fileserverHits.Store(0)
	writeText(w, http.StatusOK, "Hits reset to 0", "text/plain")
}

func handlerJSON(w http.ResponseWriter, r *http.Request) {
	type chirps struct {
		Msg string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	chirp := chirps{}
	err := decoder.Decode(&chirp)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error decoding messages: %v", err))
		return
	}

	if len(chirp.Msg) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	type cleanBody struct {
		CleanBody string `json:"cleaned_body"`
	}

	msg_valid := cleanMessage(chirp.Msg)

	payload := cleanBody{
		CleanBody: msg_valid,
	}

	respondWithJSON(w, 200, payload)
}

func cleanMessage(msg string) string {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Split(msg, " ")

	for i, word := range words {
		if slices.Contains(badWords, strings.ToLower(word)) {
			words[i] = "****"
		}
	}

	return strings.Join(words, " ")
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if _, err := w.Write(dat); err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	type returnVals struct {
		Error string `json:"error"`
	}

	respBody := returnVals{
		Error: msg,
	}
	dat, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if _, err := w.Write(dat); err != nil {
		log.Printf("Error writing response: %v", err)
	}
}
