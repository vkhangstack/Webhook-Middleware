package validator

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	// Field length limits
	MaxIDLength        = 100
	MaxZaloIDLength    = 100
	MaxNameLength      = 255
	MaxAvatarURLLength = 2048
)

var (
	// Regular expressions for validation
	alphanumericDashRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	urlRegex              = regexp.MustCompile(`^https?://[^\s]+$`)
	zaloIDRegex           = regexp.MustCompile(`^[0-9]+$`)
)

// AdminOperatorValidator validates admin operator input
type AdminOperatorValidator struct{}

// NewAdminOperatorValidator creates a new validator
func NewAdminOperatorValidator() *AdminOperatorValidator {
	return &AdminOperatorValidator{}
}

// ValidateID validates an operator ID (without modification)
func (v *AdminOperatorValidator) ValidateID(id string) error {
	if id == "" {
		return nil // ID is optional, will be auto-generated
	}

	// Check length (on raw input)
	if utf8.RuneCountInString(id) > MaxIDLength {
		return fmt.Errorf("id exceeds maximum length of %d characters", MaxIDLength)
	}

	// Check for null bytes
	if strings.Contains(id, "\x00") {
		return fmt.Errorf("id contains invalid null bytes")
	}

	// Check for valid characters (alphanumeric, dash, underscore)
	// Trim only for regex check to allow leading/trailing spaces to fail validation
	trimmedID := strings.TrimSpace(id)
	if trimmedID != id {
		return fmt.Errorf("id contains leading or trailing whitespace")
	}
	if !alphanumericDashRegex.MatchString(trimmedID) {
		return fmt.Errorf("id contains invalid characters (only alphanumeric, dash, and underscore allowed)")
	}

	return nil
}

// ValidateZaloID validates a Zalo ID (without modification)
func (v *AdminOperatorValidator) ValidateZaloID(zaloID string) error {
	// Check if empty (raw input)
	if strings.TrimSpace(zaloID) == "" {
		return fmt.Errorf("zalo_id is required")
	}

	// Check length (on raw input)
	if utf8.RuneCountInString(zaloID) > MaxZaloIDLength {
		return fmt.Errorf("zalo_id exceeds maximum length of %d characters", MaxZaloIDLength)
	}

	// Check for null bytes
	if strings.Contains(zaloID, "\x00") {
		return fmt.Errorf("zalo_id contains invalid null bytes")
	}

	// Check for leading/trailing whitespace
	trimmedZaloID := strings.TrimSpace(zaloID)
	if trimmedZaloID != zaloID {
		return fmt.Errorf("zalo_id contains leading or trailing whitespace")
	}

	// Zalo IDs should be numeric
	if !zaloIDRegex.MatchString(trimmedZaloID) {
		return fmt.Errorf("zalo_id must be numeric")
	}

	return nil
}

// ValidateName validates a name (without modification)
func (v *AdminOperatorValidator) ValidateName(name string) error {
	if name == "" {
		return nil // Name is optional
	}

	// Check for null bytes FIRST (before any processing)
	if strings.Contains(name, "\x00") {
		return fmt.Errorf("name contains invalid null bytes")
	}

	// Check length (on raw input)
	if utf8.RuneCountInString(name) > MaxNameLength {
		return fmt.Errorf("name exceeds maximum length of %d characters", MaxNameLength)
	}

	return nil
}

// ValidateAvatarURL validates an avatar URL (without modification)
func (v *AdminOperatorValidator) ValidateAvatarURL(url string) error {
	if url == "" {
		return nil // URL is optional
	}

	// Check for null bytes FIRST (before any processing)
	if strings.Contains(url, "\x00") {
		return fmt.Errorf("avatar_url contains invalid null bytes")
	}

	// Check length (on raw input)
	if utf8.RuneCountInString(url) > MaxAvatarURLLength {
		return fmt.Errorf("avatar_url exceeds maximum length of %d characters", MaxAvatarURLLength)
	}

	// Basic URL format validation (on trimmed version for flexibility)
	trimmedURL := strings.TrimSpace(url)
	if !urlRegex.MatchString(trimmedURL) {
		return fmt.Errorf("avatar_url must be a valid HTTP or HTTPS URL")
	}

	return nil
}

// SanitizeString trims whitespace only
// Note: Does NOT remove null bytes or other dangerous characters
// Those should be caught by validation first
func SanitizeString(s string) string {
	// Trim whitespace only
	return strings.TrimSpace(s)
}

// ValidateSecretKey validates the secret key format
func ValidateSecretKey(key string) error {
	if key == "" {
		return fmt.Errorf("secret key cannot be empty")
	}

	if len(key) < 8 {
		return fmt.Errorf("secret key must be at least 8 characters long")
	}

	// Check for null bytes
	if strings.Contains(key, "\x00") {
		return fmt.Errorf("secret key contains invalid characters")
	}

	return nil
}

func EscapeString(s string) string {
	// Replace backslashes first to avoid double escaping
	s = strings.ReplaceAll(s, `\`, `\\`)
	// Replace double quotes
	s = strings.ReplaceAll(s, `"`, `\"`)
	// Replace single quotes
	s = strings.ReplaceAll(s, `'`, `\'`)
	return s
}
