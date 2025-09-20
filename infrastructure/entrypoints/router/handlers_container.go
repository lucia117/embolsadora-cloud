package router

import (
	userHandler "api-concentradora/infrastructure/entrypoints/handler/user"
	companyHandler "api-concentradora/infrastructure/entrypoints/handler/company"
)

// HandlersContainer holds all handlers from the web application
type HandlersContainer struct {
	UserHandler    *userHandler.Handler
	CompanyHandler *companyHandler.Handler
}

// NewHandlersContainer creates a new instance of HandlersContainer
func NewHandlersContainer(userHandler *userHandler.Handler, companyHandler *companyHandler.Handler) *HandlersContainer {
	return &HandlersContainer{
		UserHandler:    userHandler,
		CompanyHandler: companyHandler,
	}
}
