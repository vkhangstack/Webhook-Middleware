package validator

import (
	"strings"
	"testing"
)

func TestValidateName_NullByte(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with null byte
	nameWithNullByte := "Test\x00User"
	err := v.ValidateName(nameWithNullByte)

	if err == nil {
		t.Error("Expected error for name with null byte, got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "null byte") {
		t.Errorf("Expected error message to contain 'null byte', got: %v", err)
	}
}

func TestValidateName_Valid(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with valid name
	err := v.ValidateName("John Doe")

	if err != nil {
		t.Errorf("Expected no error for valid name, got: %v", err)
	}
}

func TestValidateZaloID_NullByte(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with null byte
	zaloIDWithNullByte := "123\x00456"
	err := v.ValidateZaloID(zaloIDWithNullByte)

	if err == nil {
		t.Error("Expected error for zalo_id with null byte, got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "null byte") {
		t.Errorf("Expected error message to contain 'null byte', got: %v", err)
	}
}

func TestValidateZaloID_Valid(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with valid Zalo ID
	err := v.ValidateZaloID("1234567890")

	if err != nil {
		t.Errorf("Expected no error for valid zalo_id, got: %v", err)
	}
}

func TestValidateID_NullByte(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with null byte
	idWithNullByte := "test\x00id"
	err := v.ValidateID(idWithNullByte)

	if err == nil {
		t.Error("Expected error for id with null byte, got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "null byte") {
		t.Errorf("Expected error message to contain 'null byte', got: %v", err)
	}
}

func TestValidateAvatarURL_NullByte(t *testing.T) {
	v := NewAdminOperatorValidator()

	// Test with null byte
	urlWithNullByte := "https://example.com\x00/avatar.jpg"
	err := v.ValidateAvatarURL(urlWithNullByte)

	if err == nil {
		t.Error("Expected error for avatar_url with null byte, got nil")
	}

	if err != nil && !strings.Contains(err.Error(), "null byte") {
		t.Errorf("Expected error message to contain 'null byte', got: %v", err)
	}
}
