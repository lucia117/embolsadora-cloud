package company

import (
	"errors"
	companyDomain "api-concentradora/core/domain/company"
)

// DeleteCompanyUseCase handles deleting companies
type DeleteCompanyUseCase struct {
	companyRepo companyDomain.Repository
}

// NewDeleteCompanyUseCase creates a new instance of DeleteCompanyUseCase
func NewDeleteCompanyUseCase(companyRepo companyDomain.Repository) *DeleteCompanyUseCase {
	return &DeleteCompanyUseCase{
		companyRepo: companyRepo,
	}
}

// Execute deletes a company
func (uc *DeleteCompanyUseCase) Execute(id string) error {
	if id == "" {
		return errors.New("company ID is required")
	}

	// Check if company exists
	existingCompany, err := uc.companyRepo.GetByID(id)
	if err != nil {
		return err
	}
	if existingCompany == nil {
		return errors.New("company not found")
	}

	// Delete the company
	err = uc.companyRepo.Delete(id)
	if err != nil {
		return err
	}

	return nil
}
