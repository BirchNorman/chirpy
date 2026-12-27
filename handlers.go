package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/BirchNorman/chirpy/internal/auth"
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

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Fatalf("handlerChirps GetBearerToken error: %v", err)
	}

	userID, err := auth.ValidateJWT(tokenString, cfg.tokenSecret)
	if err != nil {
		respondWithError(w, 401, "JWT is invalid", nil) // Unauthorized
		return
	}

	if len(post.Body) > 140 {
		respondWithError(w, 400, "chirp is too long", nil)
		return
	}

	cleanBody := cleanBody(post.Body)
	post.Body = cleanBody

	chirpParams := database.CreateChirpParams{
		Body:   post.Body,
		UserID: userID,
	}

	chirpDatabase, err := cfg.dbQueries.CreateChirp(r.Context(), chirpParams)
	if err != nil {
		log.Fatalf("handlerChirps CreateChirp error: %v", err)
	}

	chirpMain := Chirp{
		ID:        chirpDatabase.ID,
		CreatedAt: chirpDatabase.CreatedAt,
		UpdatedAt: chirpDatabase.UpdatedAt,
		Body:      chirpDatabase.Body,
		UserID:    chirpDatabase.UserID,
	}

	respondWithJSON(w, 201, chirpMain)
}

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	login := Login{}
	err := decoder.Decode(&login)
	if err != nil {
		log.Printf("handlerUsers Decode error: %v", err)
	}

	hashedPassword, err := auth.HashPassword(login.Password)
	if err != nil {
		log.Printf("handlerUsers HashPassword error: %v", err)
	}

	createUserParams := database.CreateUserParams{
		HashedPassword: hashedPassword,
		Email:          login.Email,
	}

	userDatabase, err := cfg.dbQueries.CreateUser(r.Context(), createUserParams)
	if err != nil {
		log.Fatalf("handlerUsers CreateUser error: %v", err)
	}

	userMain := User{
		ID:          userDatabase.ID,
		CreatedAt:   userDatabase.CreatedAt,
		UpdatedAt:   userDatabase.UpdatedAt,
		Email:       userDatabase.Email,
		IsChirpyRed: userDatabase.IsChirpyRed.Bool,
	}

	respondWithJSON(w, 201, userMain)
}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	login := Login{}
	err := decoder.Decode(&login)
	if err != nil {
		log.Fatalf("handlerLogin Decode error: %v", err)
	}

	userDatabase, err := cfg.dbQueries.GetUserByEmail(r.Context(), login.Email)
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password", nil) // Unauthorised
		return
	}

	match, err := auth.CheckPasswordHash(login.Password, userDatabase.HashedPassword)
	if err != nil || !match {
		respondWithError(w, 401, "Incorrect email or password", nil) // Unauthorised
		return
	}

	if match == true {

		tokenString, err := auth.MakeJWT(userDatabase.ID, cfg.tokenSecret)
		if err != nil {
			log.Fatalf("handlerLogin MakeJWT error: %v", err)
		}

		refreshToken := auth.MakeRefreshToken()
		expiresAt := time.Now().AddDate(0, 0, 60)

		storeRefreshTokenParams := database.StoreRefreshTokenParams{
			Token:     refreshToken,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			UserID:    userDatabase.ID,
			ExpiresAt: expiresAt,
		}

		cfg.dbQueries.StoreRefreshToken(r.Context(), storeRefreshTokenParams)

		userMain := User{
			ID:           userDatabase.ID,
			CreatedAt:    userDatabase.CreatedAt,
			UpdatedAt:    userDatabase.UpdatedAt,
			Email:        userDatabase.Email,
			Token:        tokenString,
			RefreshToken: refreshToken,
			IsChirpyRed:  userDatabase.IsChirpyRed.Bool,
		}

		respondWithJSON(w, 200, userMain)
	}
}

func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	author_id := r.URL.Query().Get("author_id")
	sort_value := r.URL.Query().Get("sort")
	chirpsDatabase := []database.Chirp{}
	if author_id != "" {
		userID, err := uuid.Parse(author_id)
		if err != nil {
			log.Fatalf("handlerGetAllChirps Parse error: %v", err)
		}
		authorChirpsDatabase, err := cfg.dbQueries.GetChirpsForAuthor(r.Context(), userID)
		if err != nil {
			log.Fatalf("handlerGetAllChirps GetChirpsForAuthor error: %v", err)
		}
		chirpsDatabase = authorChirpsDatabase
	} else {
		allChirpsDatabase, err := cfg.dbQueries.GetAllChirps(r.Context())
		if err != nil {
			log.Fatalf("handlerGetAllChirps GetAllChirps error: %v", err)
		}
		chirpsDatabase = allChirpsDatabase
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

	if sort_value != "desc" {
		sort.Slice(chirpsMain, func(i, j int) bool { return chirpsMain[i].CreatedAt.Before(chirpsMain[j].CreatedAt) })
	} else {
		sort.Slice(chirpsMain, func(i, j int) bool { return chirpsMain[i].CreatedAt.After(chirpsMain[j].CreatedAt) })
	}

	respondWithJSON(w, 200, chirpsMain)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpIDString := r.PathValue("chirpID")
	chirpIDUUID, err := uuid.Parse(chirpIDString)
	if err != nil {
		log.Fatalf("handlerGetChirp Parse error: %v", err)
	}
	chirpDatabase, err := cfg.dbQueries.GetChirp(r.Context(), chirpIDUUID)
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

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Fatalf("handlerRefresh GetBearerToken error: %v", err)
	}

	refreshToken, err := cfg.dbQueries.GetRefreshToken(r.Context(), bearerToken)
	if err != nil || refreshToken.RevokedAt.Valid == true || refreshToken.ExpiresAt.Before(time.Now()) == true {
		respondWithError(w, 401, "refresh token is nonexistent, expired or revoked", nil)
		return
	}

	userID, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), refreshToken.Token)
	if err != nil {
		log.Fatalf("handlerRefresh GetUserFromRefreshToken error: %v", err)
	}

	tokenString, err := auth.MakeJWT(userID, cfg.tokenSecret)
	if err != nil {
		log.Fatalf("handlerRefresh MakeJWT error: %v", err)
	}

	tokenMain := Token{
		Token: tokenString,
	}

	respondWithJSON(w, 200, tokenMain)
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Fatalf("handlerRevoke GetBearerToken error: %v", err)
	}

	revokeTokenParams := database.RevokeTokenParams{
		RevokedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		UpdatedAt: time.Now(),
		Token:     bearerToken,
	}

	err = cfg.dbQueries.RevokeToken(r.Context(), revokeTokenParams)
	if err != nil {
		log.Fatalf("handlerRevoke RevokeToken error: %v", err)
	}

	w.WriteHeader(204) // Request successful but no body content
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "access token is malformed or missing", nil)
		return
	}
	userID, err := auth.ValidateJWT(tokenString, cfg.tokenSecret)
	if err != nil {
		respondWithError(w, 401, "access token is malformed or missing", nil)
		return
	}

	decoder := json.NewDecoder(r.Body)
	login := Login{}
	err = decoder.Decode(&login)
	if err != nil {
		log.Fatalf("handlerUpdateUser Decode error: %v", err)
	}

	user, err := cfg.dbQueries.GetUserByID(r.Context(), userID)
	if err != nil {
		log.Fatalf("handlerUpdateUser GetUserByID error: %v", err)
	}

	hash, err := auth.HashPassword(login.Password)
	if err != nil {
		log.Fatalf("handlerUpdateUser HashPassword error: %v", err)
	}

	if login.Password == "" || login.Email == "" || hash == user.HashedPassword || login.Email == user.Email {
		log.Fatalf("a new password and email is required")
	}

	updateUserParams := database.UpdateUserParams{
		HashedPassword: hash,
		Email:          login.Email,
		UpdatedAt:      time.Now(),
		ID:             userID,
	}

	userDatabase, err := cfg.dbQueries.UpdateUser(r.Context(), updateUserParams)
	if err != nil {
		log.Fatalf("handlerUpdateUser UpdateUser error: %v", err)
	}

	userMain := User{
		ID:          userDatabase.ID,
		CreatedAt:   userDatabase.CreatedAt,
		UpdatedAt:   userDatabase.UpdatedAt,
		Email:       userDatabase.Email,
		IsChirpyRed: userDatabase.IsChirpyRed.Bool,
	}

	respondWithJSON(w, 200, userMain)
}

func (cfg *apiConfig) handlerDelete(w http.ResponseWriter, r *http.Request) {

	decoder := json.NewDecoder(r.Body)
	login := Login{}
	decoder.Decode(&login)

	tokenString, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "access token is malformed or missing", nil)
		return
	}
	userID, err := auth.ValidateJWT(tokenString, cfg.tokenSecret)
	if err != nil {
		respondWithError(w, 401, "access token is malformed or missing", nil)
		return
	}

	chirpIDString := r.PathValue("chirpID")
	chirpIDUUID, err := uuid.Parse(chirpIDString)
	if err != nil {
		log.Fatalf("handlerDelete Parse error: %v", err)
	}
	chirpDatabase, err := cfg.dbQueries.GetChirp(r.Context(), chirpIDUUID)
	if err != nil {
		if strings.Contains(err.Error(), "sql: no rows in result set") == true {
			respondWithError(w, 404, "chirp not found", nil)
			return
		}
		log.Fatalf("Error: %v", err)
	}
	if userID != chirpDatabase.UserID {
		respondWithError(w, 403, "forbidden", nil)
		return
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), chirpDatabase.ID)
	if err != nil {
		log.Fatalf("handlerDelete DeleteChirp error: %v", err)
	}

	respondWithJSON(w, 204, "chirp sucessfully deleted")
}

func (cfg *apiConfig) handlerPolkaWebhooks(w http.ResponseWriter, r *http.Request) {

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || apiKey != cfg.polkaKey {
		respondWithError(w, 401, "API key is unauthorized", nil)
		return
	}

	decoder := json.NewDecoder(r.Body)
	upgradeRequest := UpgradeRequest{}
	err = decoder.Decode(&upgradeRequest)
	if err != nil {
		log.Fatalf("handlerPolkaWebhooks Decode error: %v", err)
	}

	if upgradeRequest.Event != "user.upgraded" {
		respondWithJSON(w, 204, "event must be user.upgraded")
		return
	}

	err = cfg.dbQueries.UpgradeByID(r.Context(), upgradeRequest.Data.UserID)
	if err != nil {
		respondWithError(w, 404, "user not found", nil) //
	}

	respondWithJSON(w, 204, "")
}
