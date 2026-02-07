package utils

import (
	"regexp"
	"strings"
)

func IsValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(strings.TrimSpace(email))
}

func IsValidUsername(username string) bool {
	return len(strings.TrimSpace(username)) >= 3
}

func IsValidPassword(password string) bool {
	return len(password) >= 6
}
