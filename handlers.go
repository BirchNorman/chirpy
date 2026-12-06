package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/BirchNorman/chirpy/internal/database"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func (cfg *apiConfig) handlerRequestCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	x := cfg.fileserverHits.Load()
	HTML := fmt.Sprintf(`
	<html>
  		<body>
    		<h1>Welcome, Chirpy Admin</h1>
    		<p>Chirpy has been visited %d times!</p>
  		</body>
	</html>
	`, x)
	fmt.Fprint(w, HTML)
}

func (cfg *apiConfig) handlerResetHits(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		respondWithError(w, http.StatusForbidden, "reset is only allowed for dev platform", nil)
		return
	}
	cfg.fileserverHits.Swap(0)
	cfg.dbQueries.DeleteUsers(r.Context())
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	post := Post{}
	err := decoder.Decode(&post)

	if len(post.Body) > 140 {
		respondWithError(w, 400, "chirp is too long", err)
		return
	}

	cleanBody := cleanBody(post.Body)
	post.Body = cleanBody

	chirpParams := database.CreateChirpParams{
		Body:   post.Body,
		UserID: post.UserID,
	}

	chirpDatabase, err := cfg.dbQueries.CreateChirp(r.Context(), chirpParams)

	chirpMain := Chirp{
		ID:        chirpDatabase.ID,
		CreatedAt: chirpDatabase.CreatedAt,
		UpdatedAt: chirpDatabase.UpdatedAt,
		Body:      chirpDatabase.Body,
		UserID:    chirpDatabase.UserID,
	}

	respondWithJSON(w, 201, chirpMain)
}

func (cfg *apiConfig) handlerUser(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	email := Email{}
	err := decoder.Decode(&email)
	if err != nil {
		log.Printf("handlerUser Decode error: %v", err)
	}

	userDatabase, err := cfg.dbQueries.CreateUser(r.Context(), email.Email)
	if err != nil {
		log.Fatalf("handlerUser CreateUser error: %v", err)
	}

	userMain := User{
		ID:        userDatabase.ID,
		CreatedAt: userDatabase.CreatedAt,
		UpdatedAt: userDatabase.UpdatedAt,
		Email:     userDatabase.Email,
	}

	respondWithJSON(w, 201, userMain)
}

func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	chirpsDatabase, err := cfg.dbQueries.GetAllChirps(context.Background())
	if err != nil {
		log.Fatalf("handlerGetAllChirps GetAllChirps error: %v", err)
	}

	chirpsMain := make([]Chirp, len(chirpsDatabase))

	for i, chirpDatabase := range chirpsDatabase {
		chirpMain := Chirp{
			ID:        chirpDatabase.ID,
			CreatedAt: chirpDatabase.CreatedAt,
			UpdatedAt: chirpDatabase.UpdatedAt,
			Body:      chirpDatabase.Body,
			UserID:    chirpDatabase.UserID,
		}

		chirpsMain[i] = chirpMain
	}

	respondWithJSON(w, 200, chirpsMain)

}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("chirpID")
	chirpIDUUID, err := uuid.Parse(chirpIDString)
	if err != nil {
		log.Fatalf("handlerGetChirp Parse error: %v", err)
	}
	chirpDatabase, err := cfg.dbQueries.GetChirp(context.Background(), chirpIDUUID)
	if err != nil {
		if strings.Contains(err.Error(), "sql: no rows in result set") == true {
			respondWithError(w, 404, "chirp not found", nil)
			return
		}
		log.Fatalf("Error: %v", err)
	}

	chirpMain := Chirp{
		ID:        chirpDatabase.ID,
		CreatedAt: chirpDatabase.CreatedAt,
		UpdatedAt: chirpDatabase.UpdatedAt,
		Body:      chirpDatabase.Body,
		UserID:    chirpDatabase.UserID,
	}

	respondWithJSON(w, 200, chirpMain)
}
