// Package password hashes and checks the passwords people sign in with.
// A password is never stored, logged or compared as itself.
package password

import (
	"errors"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Cost is bcrypt's work factor: above the library's default of 10, so a
// stolen table costs four times as much to guess through.
const Cost = 12

// MinLength is the shortest password accepted. bcrypt reads at most 72 bytes,
// so a longer one is refused rather than silently cut.
const (
	MinLength = 8
	MaxBytes  = 72
)

var (
	ErrTooShort = errors.New("the password must be at least 8 characters")
	ErrTooLong  = errors.New("the password must be at most 72 bytes")
)

// Hash returns what is stored in place of the password.
func Hash(plain string) (string, error) {
	if utf8.RuneCountInString(plain) < MinLength {
		return "", ErrTooShort
	}
	if len(plain) > MaxBytes {
		return "", ErrTooLong
	}
	h, err := bcrypt.GenerateFromPassword([]byte(plain), Cost)
	return string(h), err
}

// Check reports whether plain is the password behind hash, in constant time.
func Check(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
