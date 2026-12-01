package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32 // ptr
}

func handlerReadiness(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

func (cfg *apiConfig) handlerRequestCount(w http.ResponseWriter, req *http.Request) {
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

func (cfg *apiConfig) handlerResetHits(w http.ResponseWriter, req *http.Request) {
	cfg.fileserverHits.Swap(0)
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func handlerValidateChirp(w http.ResponseWriter, req *http.Request) {
	type respBody struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(req.Body)
	resp := respBody{}
	err := decoder.Decode(&resp)

	if len(resp.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", err)
		return
	}
	respondWithJSON(w, 200, true)

}

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	type Error struct {
		Error string `json:"error"`
	}
	resp := Error{
		Error: msg,
	}
	JSON, err := json.Marshal(&resp)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
	}
	w.WriteHeader(code)
	w.Write(JSON)
	log.Printf("Error: %s", err)
}

func respondWithJSON(w http.ResponseWriter, code int, valid bool) {
	type Valid struct {
		Valid bool `json:"valid"`
	}
	resp := Valid{
		Valid: valid,
	}
	JSON, err := json.Marshal(&resp)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
	}
	w.WriteHeader(code)
	w.Write(JSON)
}

func main() {

	const filepathRoot = "."
	const port = "8080"

	handlerFileServer := http.FileServer(http.Dir(filepathRoot))

	apiCfg := &apiConfig{
		fileserverHits: atomic.Int32{},
	}

	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", apiCfg.middlewareMetricsInc(handlerFileServer))) //
	mux.HandleFunc("GET /api/healthz", handlerReadiness)
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerRequestCount)
	mux.HandleFunc("POST /api/reset", apiCfg.handlerResetHits)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)

	fileserver := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	err := fileserver.ListenAndServe() // blocking call
	if err != nil {
		log.Fatalf("ListenAndServe error: %v", err)
	}
	log.Printf("serving on port: %v", port)

}
