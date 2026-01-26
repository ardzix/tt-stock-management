package helper

import (
	"errors"
	"fmt"
	"mime/multipart"
	"regexp"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// Custom function to return human-readable validation messages
func GetValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is required"
	case "email":
		return fe.Field() + " must be a valid email address"
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + " characters long"
	case "max":
		return fe.Field() + " must be at most " + fe.Param() + " characters long"
	default:
		return fe.Field() + " is invalid"
	}
}

func GetErrorValidation(err error) map[string][]string {
	mapError := make(map[string][]string)

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			// Convert field name to lowercase
			fieldName := strings.ToLower(fe.Field())

			if _, ok := mapError[fieldName]; !ok {
				mapError[fieldName] = []string{}
			}

			// convert the error message to have lowercase field names
			errorMsg := GetValidationMessage(fe)
			errorMsg = strings.ToLower(errorMsg[:1]) + errorMsg[1:]

			mapError[fieldName] = append(mapError[fieldName], errorMsg)
		}
	}

	return mapError
}

func ValidateImage(imageFile *multipart.FileHeader, maxSize int64) error {
	if imageFile == nil {
		return nil
	}

	if !strings.Contains(imageFile.Header.Get("Content-Type"), "image") {
		err := NewCustomError(400, "file is not an image")
		return err
	}

	if maxSize == 0 {
		maxSize = 5000000
	}

	if imageFile.Size > maxSize {
		err := NewCustomError(400, "image size is too large")
		return err
	}

	return nil
}

// FormatValidationError formats validator errors to user-friendly string
func FormatValidationError(err error) string {
	if validationErrs, ok := err.(validator.ValidationErrors); ok {
		var messages []string
		for _, fieldErr := range validationErrs {
			var message string
			switch fieldErr.Tag() {
			case "oneof":
				// Provide more informative message for oneof validation
				message = fmt.Sprintf("%s must be one of: %s (got: %v)", fieldErr.Field(), fieldErr.Param(), fieldErr.Value())
			case "required":
				message = fmt.Sprintf("%s is required", fieldErr.Field())
			default:
				message = fmt.Sprintf("%s is %s", fieldErr.Field(), fieldErr.Tag())
			}
			messages = append(messages, message)
		}
		return strings.Join(messages, ", ")
	}
	return err.Error()
}

// ValidateStrongPassword validates password strength
// Requirements:
// - Minimum 8 characters
// - At least one uppercase letter
// - At least one lowercase letter
// - At least one number
// - At least one special character
func ValidateStrongPassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasNumber {
		return errors.New("password must contain at least one number")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	// Check for common weak passwords
	weakPasswords := []string{
		"password", "password123", "12345678", "qwerty", "abc123",
		"password1", "123456789", "P@ssw0rd", "Admin123", "Welcome123",
	}
	lowerPassword := strings.ToLower(password)
	for _, weak := range weakPasswords {
		if lowerPassword == strings.ToLower(weak) {
			return errors.New("password is too common, please choose a stronger password")
		}
	}

	// Check for sequential characters (e.g., "12345", "abcde")
	if hasSequentialChars(password) {
		return errors.New("password contains sequential characters, please choose a stronger password")
	}

	return nil
}

// hasSequentialChars checks if password contains sequential characters
func hasSequentialChars(password string) bool {
	// Check for numeric sequences
	numSeqPattern := regexp.MustCompile(`(012|123|234|345|456|567|678|789|987|876|765|654|543|432|321|210)`)
	if numSeqPattern.MatchString(password) {
		return true
	}

	// Check for alphabetic sequences (case-insensitive)
	lowerPassword := strings.ToLower(password)
	alphaSeqPattern := regexp.MustCompile(`(abc|bcd|cde|def|efg|fgh|ghi|hij|ijk|jkl|klm|lmn|mno|nop|opq|pqr|qrs|rst|stu|tuv|uvw|vwx|wxy|xyz|zyx|yxw|xwv|wvu|vut|uts|tsr|srq|rqp|qpo|pon|onm|nml|mlk|lkj|kji|jih|ihg|hgf|gfe|fed|edc|dcb|cba)`)
	if alphaSeqPattern.MatchString(lowerPassword) {
		return true
	}

	return false
}
