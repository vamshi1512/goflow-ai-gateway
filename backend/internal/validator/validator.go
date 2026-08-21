package validator

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

// ValidationError represents a validation failure.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidateEmail checks if the email is valid.
func ValidateEmail(email string) error {
	if strings.TrimSpace(email) == "" {
		return &ValidationError{Field: "email", Message: "email is required"}
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return &ValidationError{Field: "email", Message: "invalid email format"}
	}
	if len(email) > 255 {
		return &ValidationError{Field: "email", Message: "email must be 255 characters or less"}
	}
	return nil
}

// ValidatePassword checks if the password meets requirements.
func ValidatePassword(password string) error {
	if password == "" {
		return &ValidationError{Field: "password", Message: "password is required"}
	}
	if utf8.RuneCountInString(password) < 8 {
		return &ValidationError{Field: "password", Message: "password must be at least 8 characters"}
	}
	if utf8.RuneCountInString(password) > 128 {
		return &ValidationError{Field: "password", Message: "password must be 128 characters or less"}
	}
	return nil
}

// ValidatePrompt checks if the prompt is valid.
func ValidatePrompt(prompt string) error {
	if strings.TrimSpace(prompt) == "" {
		return &ValidationError{Field: "prompt", Message: "prompt is required"}
	}
	if utf8.RuneCountInString(prompt) > 4096 {
		return &ValidationError{Field: "prompt", Message: "prompt must be 4096 characters or less"}
	}
	return nil
}

// ValidateModel checks if the model name is valid.
func ValidateModel(model string) error {
	if model != "" && len(model) > 64 {
		return &ValidationError{Field: "model", Message: "model must be 64 characters or less"}
	}
	return nil
}

// ValidateProvider checks if the provider name is valid.
func ValidateProvider(provider string) error {
	if provider != "" && provider != "mock" && provider != "openai" {
		return &ValidationError{Field: "provider", Message: "provider must be 'mock' or 'openai'"}
	}
	return nil
}

// ValidatePriority checks if the priority value is valid.
func ValidatePriority(priority int) error {
	if priority < 0 || priority > 10 {
		return &ValidationError{Field: "priority", Message: "priority must be between 0 and 10"}
	}
	return nil
}
