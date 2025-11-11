package model

import "time"

// User represents a user in the wallet system
type User struct {
	ID        int64     `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateUserRequest represents the request body for creating a new user
type CreateUserRequest struct {
	Username string `json:"username"`
}

// Validate checks if the create user request is valid
func (r *CreateUserRequest) Validate() error {
	if r.Username == "" {
		return ErrInvalidUsername
	}
	return nil
}
