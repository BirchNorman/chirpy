package main

import (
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
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	x := cfg.fileserverHits.Load()
	fmt.Fprintf(w, "Hits: %d", x)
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
	mux.HandleFunc("GET /api/metrics", apiCfg.handlerRequestCount)
	mux.HandleFunc("POST /api/reset", apiCfg.handlerResetHits)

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
