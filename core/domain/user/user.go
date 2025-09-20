package user

// User represents a user in the system
type User struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Pass    string `json:"pass"`
	Company string `json:"company"`
	Rol     string `json:"rol"`
}

// CreateUserRequest represents the request to create a new user
type CreateUserRequest struct {
	User    string `json:"user"`
	Pass    string `json:"pass"`
	Company string `json:"company"`
	Rol     string `json:"rol"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	User    string `json:"user,omitempty"`
	Pass    string `json:"pass,omitempty"`
	Company string `json:"company,omitempty"`
	Rol     string `json:"rol,omitempty"`
}
