package models

// UserResponse represents the HTTP response for user operations
type UserResponse struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Company string `json:"company"`
	Rol     string `json:"rol"`
	// Note: Password is not included in response for security
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ListUsersResponse represents the response for listing users
type ListUsersResponse struct {
	Users []UserResponse `json:"users"`
	Count int            `json:"count"`
}
