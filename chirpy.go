package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rafael0rueda/chirpy/internal/database"
	"time"

	"github.com/google/uuid"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	User_id   uuid.UUID `json:"user_id"`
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
