package main

import (
	"log"

	userUseCase "api-concentradora/core/usecase/user"
	companyUseCase "api-concentradora/core/usecase/company"
	userHandler "api-concentradora/infrastructure/entrypoints/handler/user"
	companyHandler "api-concentradora/infrastructure/entrypoints/handler/company"
	"api-concentradora/infrastructure/entrypoints/router"
	memoryUserRepo "api-concentradora/infrastructure/adapters/repositories/memory/user"
	memoryCompanyRepo "api-concentradora/infrastructure/adapters/repositories/memory/company"
)

func main() {
	// Initialize repositories
	userRepo := memoryUserRepo.NewInMemoryUserRepository()
	companyRepo := memoryCompanyRepo.NewInMemoryCompanyRepository()

	// Initialize user use cases
	createUserUC := userUseCase.NewCreateUserUseCase(userRepo)
	getUserUC := userUseCase.NewGetUserUseCase(userRepo)
	updateUserUC := userUseCase.NewUpdateUserUseCase(userRepo)
	deleteUserUC := userUseCase.NewDeleteUserUseCase(userRepo)

	// Initialize company use cases
	createCompanyUC := companyUseCase.NewCreateCompanyUseCase(companyRepo)
	getCompanyUC := companyUseCase.NewGetCompanyUseCase(companyRepo)
	updateCompanyUC := companyUseCase.NewUpdateCompanyUseCase(companyRepo)
	deleteCompanyUC := companyUseCase.NewDeleteCompanyUseCase(companyRepo)

	// Initialize handlers
	userHandlerInstance := userHandler.NewHandler(createUserUC, getUserUC, updateUserUC, deleteUserUC)
	companyHandlerInstance := companyHandler.NewHandler(createCompanyUC, getCompanyUC, updateCompanyUC, deleteCompanyUC)

	// Initialize handlers container
	handlersContainer := router.NewHandlersContainer(userHandlerInstance, companyHandlerInstance)

	// Initialize web application
	webApp := router.NewWebApplication(handlersContainer)

	// Start server
	log.Fatal(webApp.Start())
}
