package models

// CreateUserRequest represents the HTTP request to create a user
type CreateUserRequest struct {
	User    string `json:"user"`
	Pass    string `json:"pass"`
	Company string `json:"company"`
	Rol     string `json:"rol"`
}

// UpdateUserRequest represents the HTTP request to update a user
type UpdateUserRequest struct {
	User    string `json:"user,omitempty"`
	Pass    string `json:"pass,omitempty"`
	Company string `json:"company,omitempty"`
	Rol     string `json:"rol,omitempty"`
}
