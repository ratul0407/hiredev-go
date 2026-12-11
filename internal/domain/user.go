package domain

import (
	"errors"
	"regexp"

	"github.com/google/uuid"
)

var (
	ErrInvalidEmail      = errors.New("Invalid Email")
	ErrTooShortName      = errors.New("Name should be at least 4 characters long")
	ErrInvalidProperties = errors.New("Please provide valid properties")
	ErrInvalidPassword   = errors.New("Password must be 8 characters long")
)

var EMAIL_REGEX = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

type User struct {
	ID       uuid.UUID
	Email    string
	Name     string
	Password string
}

func NewUser(name string, email string, password string) (*User, error) {
	if name == "" || email == "" || password == "" {
		return nil, ErrInvalidProperties
	}
	if len(name) < 4 {
		return nil, ErrTooShortName
	}
	if len(password) < 8 {
		return nil, ErrInvalidPassword
	}
	if !EMAIL_REGEX.MatchString(email) {
		return nil, ErrInvalidEmail
	}

	return &User{ID: uuid.New(), Name: name, Email: email}, nil
}
