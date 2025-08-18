package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email string `json:"email"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}
	user, err := cfg.db.CreateUser(r.Context(), params.Email)
	userJson := User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not add user", err)
	}
	respondWithJSON(w, http.StatusCreated, userJson)

}

func (cfg *apiConfig) deleteUsers(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "Does not have access to prod env", nil)
	}
	err := cfg.db.DeleteUsers(r.Context())

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not delete users", err)
	}
	type returnVals struct {
		Message string `json:"msg"`
	}
	respondWithJSON(w, http.StatusOK, returnVals{
		Message: "Deleted all Users",
	})

}
