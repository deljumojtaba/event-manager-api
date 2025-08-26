package utils

import "net/mail"

// IsValidEmail returns true if the provided string is a valid email address.
func IsValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}
