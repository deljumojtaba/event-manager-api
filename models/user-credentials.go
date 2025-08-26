package models

// UserCredentials represents the user's login credentials
type UserCredentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
