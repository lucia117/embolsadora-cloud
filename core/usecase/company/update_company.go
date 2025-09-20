package company

import (
	"errors"
	"time"
	companyDomain "api-concentradora/core/domain/company"
)

// UpdateCompanyUseCase handles updating companies
type UpdateCompanyUseCase struct {
	companyRepo companyDomain.Repository
}

// NewUpdateCompanyUseCase creates a new instance of UpdateCompanyUseCase
func NewUpdateCompanyUseCase(companyRepo companyDomain.Repository) *UpdateCompanyUseCase {
	return &UpdateCompanyUseCase{
		companyRepo: companyRepo,
	}
}

// Execute updates a company
func (uc *UpdateCompanyUseCase) Execute(id string, req *companyDomain.UpdateCompanyRequest) (*companyDomain.Company, error) {
	if id == "" {
		return nil, errors.New("company ID is required")
	}

	// Check if company exists
	existingCompany, err := uc.companyRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existingCompany == nil {
		return nil, errors.New("company not found")
	}

	// If name is being updated, check if new name already exists
	if req.Name != "" && req.Name != existingCompany.Name {
		existingByName, _ := uc.companyRepo.GetByName(req.Name)
		if existingByName != nil {
			return nil, errors.New("company name already exists")
		}
	}

	// Update the company
	updatedCompany, err := uc.companyRepo.Update(id, req)
	if err != nil {
		return nil, err
	}

	// Update the UpdatedAt timestamp
	updatedCompany.UpdatedAt = time.Now()

	return updatedCompany, nil
}