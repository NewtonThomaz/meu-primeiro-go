package models

type Usuario struct {
	ID    int64  `json:"id,omitempty"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
}