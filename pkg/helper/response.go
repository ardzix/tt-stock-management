package helper

import (
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Code    int         `json:"code"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Error   interface{} `json:"error"`
}

type PaginationResponse struct {
	TotalCount int `json:"total_count"`
	TotalPages int `json:"total_pages"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
}

type IndexResponse struct {
	List       interface{}         `json:"list"`
	Pagination *PaginationResponse `json:"pagination"`
}

// SendSuccess sends a success response
func SendSuccess(c *fiber.Ctx, code int, message string, data interface{}) error {
	return c.Status(code).JSON(Response{
		Code:    code,
		Success: true,
		Message: message,
		Data:    data,
		Error:   nil,
	})
}

// SendError sends an error response
func SendError(c *fiber.Ctx, code int, message string, err interface{}) error {
	return c.Status(code).JSON(Response{
		Code:    code,
		Success: false,
		Message: message,
		Data:    nil,
		Error:   err,
	})
}

// SendBadRequest sends a 400 bad request response
func SendBadRequest(c *fiber.Ctx, message string) error {
	return SendError(c, fiber.StatusBadRequest, message, nil)
}

// SendUnauthorized sends a 401 unauthorized response
func SendUnauthorized(c *fiber.Ctx, message string) error {
	return SendError(c, fiber.StatusUnauthorized, message, nil)
}

// SendForbidden sends a 403 forbidden response
func SendForbidden(c *fiber.Ctx, message string) error {
	return SendError(c, fiber.StatusForbidden, message, nil)
}

// SendNotFound sends a 404 not found response
func SendNotFound(c *fiber.Ctx, message string) error {
	return SendError(c, fiber.StatusNotFound, message, nil)
}

// SendInternalServerError sends a 500 internal server error response
func SendInternalServerError(c *fiber.Ctx, message string) error {
	return SendError(c, fiber.StatusInternalServerError, message, nil)
}
