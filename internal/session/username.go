package session

import (
	"errors"
)

var (
	ErrUsernameEmpty         = errors.New("username is empty")
	ErrUsernameTooLong       = errors.New("username exceeds 32 characters")
	ErrUsernameInvalidChars  = errors.New("username contains invalid characters; only letters, digits, underscores, and hyphens are allowed")
)

func ValidateUsername(s string) error {
	if len(s) == 0 {
		return ErrUsernameEmpty
	}
	if len([]rune(s)) > 32 {
		return ErrUsernameTooLong
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return ErrUsernameInvalidChars
		}
	}
	return nil
}
