package utils

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

// ValidateEmail validates an email address
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidatePhone validates a phone number
func ValidatePhone(phone string) bool {
	// Simple phone validation - adjust for your needs
	pattern := `^[\+]?[1-9][\d]{0,15}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

// ValidateURL validates a URL
func ValidateURL(url string) bool {
	pattern := `^(https?|ftp)://[^\s/$.?#].[^\s]*$`
	matched, _ := regexp.MatchString(pattern, url)
	return matched
}

// ValidateUUID validates a UUID
func ValidateUUID(uuid string) bool {
	pattern := `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`
	matched, _ := regexp.MatchString(pattern, strings.ToLower(uuid))
	return matched
}

// ValidatePassword validates a password
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password)

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return fmt.Errorf("password must contain at least one number")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// ValidateDate validates a date string
func ValidateDate(dateStr, format string) bool {
	_, err := time.Parse(format, dateStr)
	return err == nil
}

// ValidateJSON validates if a string is valid JSON
func ValidateJSON(str string) bool {
	return json.Valid([]byte(str))
}

// SanitizeSQL sanitizes SQL input
func SanitizeSQL(input string) string {
	// Remove SQL comments
	input = regexp.MustCompile(`--.*`).ReplaceAllString(input, "")
	input = regexp.MustCompile(`/\*.*?\*/`).ReplaceAllString(input, "")

	// Remove common SQL injection patterns
	dangerousPatterns := []string{
		`(?i)\b(union|select|insert|update|delete|drop|alter|create|exec|execute)\b`,
		`(?i)\b(where|from|join|having|group by|order by)\b`,
		`['";]`,
	}

	for _, pattern := range dangerousPatterns {
		input = regexp.MustCompile(pattern).ReplaceAllString(input, "")
	}

	return strings.TrimSpace(input)
}

// ValidateCreditCard validates a credit card number (Luhn algorithm)
func ValidateCreditCard(number string) bool {
	// Remove spaces and dashes
	number = regexp.MustCompile(`[\s-]+`).ReplaceAllString(number, "")

	// Check if it's all digits
	if !regexp.MustCompile(`^\d+$`).MatchString(number) {
		return false
	}

	// Luhn algorithm
	sum := 0
	alternate := false
	for i := len(number) - 1; i >= 0; i-- {
		n := int(number[i] - '0')
		if alternate {
			n *= 2
			if n > 9 {
				n = (n % 10) + 1
			}
		}
		sum += n
		alternate = !alternate
	}

	return sum%10 == 0
}

// ValidateIPAddress validates an IP address
func ValidateIPAddress(ip string) bool {
	pattern := `^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$`
	matched, _ := regexp.MatchString(pattern, ip)
	return matched
}

// ValidateDomain validates a domain name
func ValidateDomain(domain string) bool {
	pattern := `^([a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, domain)
	return matched
}

// ValidateNotEmpty validates that a string is not empty
func ValidateNotEmpty(str string) bool {
	return strings.TrimSpace(str) != ""
}

// ValidateLength validates string length
func ValidateLength(str string, min, max int) bool {
	length := len(strings.TrimSpace(str))
	return length >= min && length <= max
}

// ValidateNumeric validates if a string is numeric
func ValidateNumeric(str string) bool {
	return regexp.MustCompile(`^\d+$`).MatchString(str)
}

// ValidateAlphanumeric validates if a string is alphanumeric
func ValidateAlphanumeric(str string) bool {
	return regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(str)
}

// ValidateRange validates if a number is within range
func ValidateRange(num, min, max int) bool {
	return num >= min && num <= max
}
