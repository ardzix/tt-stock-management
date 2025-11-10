package helper

import (
	"errors"
	"fmt"
	"mime/multipart"
	"strings"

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
			message := fmt.Sprintf("%s is %s", fieldErr.Field(), fieldErr.Tag())
			messages = append(messages, message)
		}
		return strings.Join(messages, ", ")
	}
	return err.Error()
}
