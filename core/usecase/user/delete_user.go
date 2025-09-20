package user

import (
	"errors"
	userDomain "api-concentradora/core/domain/user"
)

// DeleteUserUseCase handles deleting users
type DeleteUserUseCase struct {
	userRepo userDomain.Repository
}

// NewDeleteUserUseCase creates a new instance of DeleteUserUseCase
func NewDeleteUserUseCase(userRepo userDomain.Repository) *DeleteUserUseCase {
	return &DeleteUserUseCase{
		userRepo: userRepo,
	}
}

// Execute deletes a user
func (uc *DeleteUserUseCase) Execute(id string) error {
	if id == "" {
		return errors.New("user ID is required")
	}

	// Check if user exists
	existingUser, err := uc.userRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existingUser == nil {
		return errors.New("user not found")
	}

	return uc.userRepo.Delete(id)
}
