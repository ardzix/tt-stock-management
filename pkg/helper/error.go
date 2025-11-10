package helper

// CustomError holds detailed error information
type CustomError struct {
	Code    int
	Message string
}

func (e *CustomError) Error() string {
	return e.Message
}

// Helper function to create custom errors
func NewCustomError(code int, msg string) *CustomError {
	return &CustomError{Code: code, Message: msg}
}
