package session

import (
	"regexp"
	"testing"

	"pgregory.net/rapid"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid simple", "alice", nil},
		{"valid with underscore", "hello_world", nil},
		{"valid with hyphen", "hello-world", nil},
		{"valid digits", "user123", nil},
		{"valid mixed", "A-Z_09", nil},
		{"valid single char", "a", nil},
		{"valid 32 chars", "abcdefghijklmnopqrstuvwxyz123456", nil},
		{"empty string", "", ErrUsernameEmpty},
		{"33 chars", "abcdefghijklmnopqrstuvwxyz1234567", ErrUsernameTooLong},
		{"with space", "hello world", ErrUsernameInvalidChars},
		{"with @", "user@name", ErrUsernameInvalidChars},
		{"with unicode", "héllo", ErrUsernameInvalidChars},
		{"with dot", "hello.world", ErrUsernameInvalidChars},
		{"with slash", "hello/world", ErrUsernameInvalidChars},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUsername(tt.input)
			if err != tt.wantErr {
				t.Errorf("ValidateUsername(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestProperty_UsernameValidation(t *testing.T) {
	validPattern := regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

	rapid.Check(t, func(t *rapid.T) {
		s := rapid.String().Draw(t, "username")

		err := ValidateUsername(s)
		shouldBeValid := validPattern.MatchString(s)

		if shouldBeValid && err != nil {
			t.Errorf("ValidateUsername(%q) = %v, expected valid", s, err)
		}
		if !shouldBeValid && err == nil {
			t.Errorf("ValidateUsername(%q) = nil, expected error", s)
		}
	})
}
