package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
)

func respondWithError(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		log.Fatalf("Error: %v", err) //
	}
	resp := Error{
		Error: msg,
	}
	JSON, err := json.Marshal(&resp)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	w.Write(JSON)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	resp := payload
	JSON, err := json.Marshal(&resp)
	if err != nil {
		log.Fatalf("Error marshalling JSON: %s", err)
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	w.Write(JSON)
}

func cleanBody(chirpBody string) (cleanBody string) {

	profaneWords := []string{"kerfuffle", "sharbert", "fornax"}
	cleanWords := []string{}

	words := strings.Split(chirpBody, " ")
	for _, word := range words {
		lowerWord := strings.ToLower(word)
		profane := slices.Contains(profaneWords, lowerWord)
		if profane == true {
			cleanWords = append(cleanWords, "****")
		} else {
			cleanWords = append(cleanWords, word)
		}
	}

	cleanBody = strings.Join(cleanWords, " ")

	return cleanBody
}
