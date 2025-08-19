package main

import (
	"log"
	"net/http"
	"time"

	"github.com/retrophozeac/chirpy/internal/auth"
)

func (cfg *apiConfig) refreshAccessToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token", err)
	}
	refreshToken, err1 := cfg.db.GetRefreshToken(r.Context(), refreshTokenString)
	if err1 != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad refresh token", err)
	}
	log.Println("ExpiresAt:", refreshToken.ExpiresAt)
	log.Println("Is Expired:", refreshToken.ExpiresAt.Before(time.Now()))
	log.Println("RevokedAt:", refreshToken.RevokedAt) // This will show if Valid is true/false and the Time if valid
	log.Println("Is Revoked (Valid field):", refreshToken.RevokedAt.Valid)

	if refreshToken.ExpiresAt.Before(time.Now()) || refreshToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Bad refresh token", err)
	}
	accessToken, err2 := auth.MakeJWT(
		refreshToken.UserID,
		cfg.jwt,
	)
	if err2 != nil {
		respondWithError(w, http.StatusInternalServerError, "Could not generate Access token", err2)
	}
	type returnVals struct {
		Token string `json:"token"`
	}
	respondWithJSON(w, http.StatusOK, returnVals{Token: accessToken})

}

func (cfg *apiConfig) revokeAccessToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token", err)
	}
	err1 := cfg.db.RevokeRefreshToken(r.Context(), refreshTokenString)
	if err1 != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad refresh token", err1)
	}
	w.WriteHeader(http.StatusNoContent)
}
