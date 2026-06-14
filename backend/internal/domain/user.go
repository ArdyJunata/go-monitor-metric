package domain

import "time"

// User represents a registered account in the SneakFeet system.
type User struct {
	ID           string
	Name         string
	Email        string    // must be unique
	PasswordHash string    // bcrypt hash, never plain text
	Role         string    // always "customer"
	CreatedAt    time.Time
}
