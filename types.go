package main

import (
	"time"

	"github.com/google/uuid"
)

type Error struct {
	Error string `json:"error"`
}

type Post struct {
	Body string `json:"body"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type Login struct {
	Password string `json:"password"`
	Email    string `json:"email"`
}

type Token struct {
	Token string `json:"token"`
}

type UpgradeRequest struct {
	Event string `json:"event"`
	Data  Data   `json:"data"`
}

type Data struct {
	UserID uuid.UUID `json:"user_id"`
}
