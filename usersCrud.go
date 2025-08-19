package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/retrophozeac/chirpy/internal/auth"
	"github.com/retrophozeac/chirpy/internal/database"
)

func (cfg *apiConfig) createUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}
	hashed_password, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error hashing password", err)
	}
	createUserParams := database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashed_password,
	}
	user, err := cfg.db.CreateUser(r.Context(), createUserParams)
	userJson := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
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

func (cfg *apiConfig) loginUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err)
		return
	}
	user, err := cfg.db.GetUser(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "User not found", err)
	}
	err1 := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err1 != nil {
		respondWithError(w, http.StatusUnauthorized, "Wrong Password", err)
	}

	accessToken, err := auth.MakeJWT(
		user.ID,
		cfg.jwt,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create access JWT", err)
		return
	}
	refresh_token, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating Refresh token", err)
	}
	createRefreshParams := database.CreateRefreshTokenParams{
		Token:  refresh_token,
		UserID: user.ID,
	}
	err2 := cfg.db.CreateRefreshToken(r.Context(), createRefreshParams)

	if err2 != nil {
		respondWithError(w, http.StatusInternalServerError, "Error saving Refresh token", err)
	}

	userJson := User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        accessToken,
		RefreshToken: refresh_token,
		IsChirpyRed:  user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, userJson)

}

func (cfg *apiConfig) UpdateEmailPassword(w http.ResponseWriter, r *http.Request) {
	accessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid access token", err)
		return
	}
	type parameters struct {
		UpdateEmail    string `json:"email"`
		UpdatePassword string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err2 := decoder.Decode(&params)
	if err2 != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err2)
		return
	}
	hashed_password, err3 := auth.HashPassword(params.UpdatePassword)
	if err3 != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash Password", err3)
		return
	}
	user_id, err1 := auth.ValidateJWT(accessToken, cfg.jwt)
	if err1 != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err1)
		return
	}
	updateUserParams := database.UpdateEmailPasswordParams{
		Email:          params.UpdateEmail,
		HashedPassword: hashed_password,
		ID:             user_id,
	}
	user, err4 := cfg.db.UpdateEmailPassword(r.Context(), updateUserParams)
	if err4 != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't update user", err4)
		return
	}
	userJson := User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}
	respondWithJSON(w, http.StatusOK, userJson)

}

func (cfg *apiConfig) UpdateChirpyRed(w http.ResponseWriter, r *http.Request) {
	ApiKey, err := auth.GetPolkaAPIKey(r.Header)
	if ApiKey != cfg.polkApiKey {
		respondWithError(w, http.StatusUnauthorized, "Wrong api key", err)
	}
	type parameters struct {
		Event string `json:"event"`
		Data  struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err2 := decoder.Decode(&params)
	if err2 != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters", err2)
		return
	}
	if params.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	uuid_user_id, err := uuid.Parse(params.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "bad user_id", err)
		return
	}
	err3 := cfg.db.UpdateChirpyRed(r.Context(), uuid_user_id)
	if err3 != nil {
		respondWithError(w, http.StatusNotFound, "user not found", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}
