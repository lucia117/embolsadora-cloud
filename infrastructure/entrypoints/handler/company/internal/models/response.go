package models

import "time"

// CompanyResponse represents the HTTP response for company operations
type CompanyResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Address     string    `json:"address"`
	Phone       string    `json:"phone"`
	Email       string    `json:"email"`
	Website     string    `json:"website"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ListCompaniesResponse represents the response for listing companies
type ListCompaniesResponse struct {
	Companies []CompanyResponse `json:"companies"`
	Count     int               `json:"count"`
}
