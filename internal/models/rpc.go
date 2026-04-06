package models

import "github.com/google/uuid"

type UserRequest struct {
	Action string     `json:"action"`
	Pars   UserParams `json:"params"`
}

type UserParams struct {
	ID        uuid.UUID `json:"id,omitempty"`
	FirstName string    `json:"firstName,omitempty"`
	LastName  string    `json:"lastName,omitempty"`
	Email     string    `json:"email,omitempty"`
}

type UserResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}
