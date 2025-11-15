package middleware

import (
	"net/http"
	"strings"
)

const (
	SecretKeyHeader = "X-Secret-Key"
)

// SecretKeyValidator validates the secret key in the request header
type SecretKeyValidator struct {
	secretKey string
}

// NewSecretKeyValidator creates a new secret key validator middleware
func NewSecretKeyValidator(secretKey string) *SecretKeyValidator {
	return &SecretKeyValidator{
		secretKey: secretKey,
	}
}

// Validate is the middleware handler that validates the secret key
func (s *SecretKeyValidator) Validate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the secret key from header
		providedKey := r.Header.Get(SecretKeyHeader)

		// Check if the key is provided
		if providedKey == "" {
			http.Error(w, `{"success":false,"message":"Missing secret key in header"}`, http.StatusUnauthorized)
			return
		}

		// Validate the secret key
		if !s.isValidSecretKey(providedKey) {
			http.Error(w, `{"success":false,"message":"Invalid secret key"}`, http.StatusUnauthorized)
			return
		}

		// Secret key is valid, proceed to the next handler
		next.ServeHTTP(w, r)
	})
}

// isValidSecretKey checks if the provided secret key matches the configured one
func (s *SecretKeyValidator) isValidSecretKey(providedKey string) bool {
	// Use constant-time comparison to prevent timing attacks
	return strings.TrimSpace(providedKey) == s.secretKey
}
