package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/retrophozeac/chirpy/internal/auth"
	"github.com/retrophozeac/chirpy/internal/database"
)

func (cfg *apiConfig) createChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Body string `json:"body"`
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid token", err)
		return
	}
	user_id, err := auth.ValidateJWT(token, cfg.jwt)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err)
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err1 := decoder.Decode(&params)

	if err1 != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long", nil)
		return
	}
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	cleaned := getCleanedBody(params.Body, badWords)
	arg := database.CreateChirpParams{
		Body:   cleaned,
		UserID: user_id,
	}
	chirp, err := cfg.db.CreateChirp(r.Context(), arg)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "unable to create chirp", err)
	}
	chirpResponse := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(w, http.StatusCreated, chirpResponse)
}
func getCleanedBody(body string, badWords map[string]struct{}) string {
	words := strings.Split(body, " ")
	for i, word := range words {
		loweredWord := strings.ToLower(word)
		if _, ok := badWords[loweredWord]; ok {
			words[i] = "****"
		}
	}
	cleaned := strings.Join(words, " ")
	return cleaned
}

func (cfg *apiConfig) getChirps(w http.ResponseWriter, r *http.Request) {

	s := r.URL.Query().Get("author_id")
	sort := r.URL.Query().Get("sort")
	if sort == "" {
		sort = "asc"
	}
	// s is a string that contains the value of the author_id query parameter
	// if it exists, or an empty string if it doesn't
	var chirps []database.Chirp
	var err error

	if s != "" {
		uuid_user, errParse := uuid.Parse(s)
		if errParse != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid user_id", errParse)
			return
		}
		chirps, err = cfg.db.GetChirpsAuthor(r.Context(), uuid_user)
	} else {
		if sort == "asc" {
			chirps, err = cfg.db.GetChirpsASC(r.Context())
		} else {
			chirps, err = cfg.db.GetChirpsDESC(r.Context())
		}

	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not get chirps", err)
		return
	}

	result := []Chirp{}
	for _, chirp := range chirps {
		chirpResponse := Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		}
		result = append(result, chirpResponse)
	}
	respondWithJSON(w, http.StatusOK, result)

}

func (cfg *apiConfig) getChirp(w http.ResponseWriter, r *http.Request) {
	chirp_id := r.PathValue("chirpID")
	chirp_id_uuid, err := uuid.Parse(chirp_id)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	chirp, err := cfg.db.GetChirp(r.Context(), chirp_id_uuid)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found", err)
	}
	chirpResponse := Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:    chirp.UserID,
	}
	respondWithJSON(w, http.StatusOK, chirpResponse)

}

func (cfg *apiConfig) DeleteChirp(w http.ResponseWriter, r *http.Request) {
	chirp_id := r.PathValue("chirpID")
	chirp_id_uuid, err := uuid.Parse(chirp_id)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chirp ID", err)
		return
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err)
		return
	}
	user_id, err := auth.ValidateJWT(token, cfg.jwt)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err)
		return
	}
	chirp, err := cfg.db.GetChirp(r.Context(), chirp_id_uuid)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found", err)
		return
	}
	if chirp.UserID != user_id {
		respondWithError(w, http.StatusForbidden, "Forbidden", err)
		return
	}
	deleteChirpParams := database.DeleteChirpParams{
		UserID: user_id,
		ID:     chirp_id_uuid,
	}
	err1 := cfg.db.DeleteChirp(r.Context(), deleteChirpParams)
	if err1 != nil {
		respondWithError(w, http.StatusInternalServerError, "error deleting chirp", err1)
	}
	w.WriteHeader(http.StatusNoContent)
}
