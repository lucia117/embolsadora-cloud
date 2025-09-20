package user

import (
	"errors"
	"github.com/google/uuid"
	userDomain "api-concentradora/core/domain/user"
)

// CreateUserUseCase handles the creation of new users
type CreateUserUseCase struct {
	userRepo userDomain.Repository
}

// NewCreateUserUseCase creates a new instance of CreateUserUseCase
func NewCreateUserUseCase(userRepo userDomain.Repository) *CreateUserUseCase {
	return &CreateUserUseCase{
		userRepo: userRepo,
	}
}

// Execute creates a new user
func (uc *CreateUserUseCase) Execute(req *userDomain.CreateUserRequest) (*userDomain.User, error) {
	if req.User == "" {
		return nil, errors.New("username is required")
	}
	if req.Pass == "" {
		return nil, errors.New("password is required")
	}
	if req.Company == "" {
		return nil, errors.New("company is required")
	}
	if req.Rol == "" {
		return nil, errors.New("rol is required")
	}

	// Check if user already exists
	existingUser, _ := uc.userRepo.GetByUsername(req.User)
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}

	// Create new user
	user := &userDomain.User{
		ID:      uuid.New().String(),
		User:    req.User,
		Pass:    req.Pass, // In production, hash the password
		Company: req.Company,
		Rol:     req.Rol,
	}

	err := uc.userRepo.Save(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
