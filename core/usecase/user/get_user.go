package user

import (
	userDomain "api-concentradora/core/domain/user"
	"errors"
)

// GetUserUseCase handles getting user information
type GetUserUseCase struct {
	userRepo userDomain.Repository
}

// NewGetUserUseCase creates a new instance of GetUserUseCase
func NewGetUserUseCase(userRepo userDomain.Repository) *GetUserUseCase {
	return &GetUserUseCase{
		userRepo: userRepo,
	}
}

// ExecuteByID gets a user by ID
func (uc *GetUserUseCase) ExecuteByID(id string) (*userDomain.User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	user, err := uc.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// ExecuteByUsername gets a user by username
func (uc *GetUserUseCase) ExecuteByUsername(username string) (*userDomain.User, error) {
	if username == "" {
		return nil, errors.New("username is required")
	}

	user, err := uc.userRepo.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// ExecuteList gets all users
func (uc *GetUserUseCase) ExecuteList() ([]*userDomain.User, error) {
	return uc.userRepo.List()
}
