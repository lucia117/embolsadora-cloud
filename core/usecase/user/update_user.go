package user

import (
	"errors"
	userDomain "api-concentradora/core/domain/user"
)

// UpdateUserUseCase handles updating user information
type UpdateUserUseCase struct {
	userRepo userDomain.Repository
}

// NewUpdateUserUseCase creates a new instance of UpdateUserUseCase
func NewUpdateUserUseCase(userRepo userDomain.Repository) *UpdateUserUseCase {
	return &UpdateUserUseCase{
		userRepo: userRepo,
	}
}

// Execute updates a user
func (uc *UpdateUserUseCase) Execute(id string, req *userDomain.UpdateUserRequest) (*userDomain.User, error) {
	if id == "" {
		return nil, errors.New("user ID is required")
	}

	// Check if user exists
	existingUser, err := uc.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existingUser == nil {
		return nil, errors.New("user not found")
	}

	// If username is being updated, check it doesn't already exist
	if req.User != "" && req.User != existingUser.User {
		userWithSameName, _ := uc.userRepo.GetByUsername(req.User)
		if userWithSameName != nil {
			return nil, errors.New("username already exists")
		}
	}

	updatedUser, err := uc.userRepo.Update(id, req)
	if err != nil {
		return nil, err
	}

	return updatedUser, nil
}
