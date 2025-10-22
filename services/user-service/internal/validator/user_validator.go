package validator

import (
	"fmt"
	"regexp"
	"strings"
)

// UserValidator provides validation for user-related operations
type UserValidator struct {
	emailRegex *regexp.Regexp
}

// NewUserValidator creates a new user validator
func NewUserValidator() *UserValidator {
	return &UserValidator{
		emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`),
	}
}

// ValidateEmail validates email format
func (v *UserValidator) ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}
	
	if !v.emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}
	
	return nil
}

// ValidateName validates user name
func (v *UserValidator) ValidateName(name string) error {
	name = strings.TrimSpace(name)
	
	if name == "" {
		return fmt.Errorf("name is required")
	}
	
	if len(name) < 2 {
		return fmt.Errorf("name must be at least 2 characters")
	}
	
	if len(name) > 100 {
		return fmt.Errorf("name must not exceed 100 characters")
	}
	
	return nil
}

// ValidatePassword validates password strength
func (v *UserValidator) ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}
	
	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}
	
	if len(password) > 72 {
		return fmt.Errorf("password must not exceed 72 characters")
	}
	
	return nil
}

// ValidateUserID validates user ID format
func (v *UserValidator) ValidateUserID(id string) error {
	if id == "" {
		return fmt.Errorf("user ID is required")
	}
	
	// UUID validation (basic)
	if len(id) < 32 {
		return fmt.Errorf("invalid user ID format")
	}
	
	return nil
}
