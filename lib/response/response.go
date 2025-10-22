package response

import "net/http"

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Success creates a successful response
func Success(data interface{}, message string) Response {
	return Response{
		Success: true,
		Message: message,
		Data:    data,
	}
}

// Error creates an error response
func Error(err string, message string) Response {
	return Response{
		Success: false,
		Message: message,
		Error:   err,
	}
}

// HTTPStatusFromError returns appropriate HTTP status code
func HTTPStatusFromError(err error) int {
	if err == nil {
		return http.StatusOK
	}
	
	// You can extend this with custom error types
	return http.StatusInternalServerError
}
