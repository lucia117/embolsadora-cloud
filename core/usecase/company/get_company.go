package company

import (
	"errors"
	companyDomain "api-concentradora/core/domain/company"
)

// GetCompanyUseCase handles retrieving companies
type GetCompanyUseCase struct {
	companyRepo companyDomain.Repository
}

// NewGetCompanyUseCase creates a new instance of GetCompanyUseCase
func NewGetCompanyUseCase(companyRepo companyDomain.Repository) *GetCompanyUseCase {
	return &GetCompanyUseCase{
		companyRepo: companyRepo,
	}
}

// ExecuteByID retrieves a company by ID
func (uc *GetCompanyUseCase) ExecuteByID(id string) (*companyDomain.Company, error) {
	if id == "" {
		return nil, errors.New("company ID is required")
	}

	company, err := uc.companyRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if company == nil {
		return nil, errors.New("company not found")
	}

	return company, nil
}

// ExecuteByName retrieves a company by name
func (uc *GetCompanyUseCase) ExecuteByName(name string) (*companyDomain.Company, error) {
	if name == "" {
		return nil, errors.New("company name is required")
	}

	company, err := uc.companyRepo.GetByName(name)
	if err != nil {
		return nil, err
	}

	if company == nil {
		return nil, errors.New("company not found")
	}

	return company, nil
}

// ExecuteList retrieves all companies
func (uc *GetCompanyUseCase) ExecuteList() ([]*companyDomain.Company, error) {
	companies, err := uc.companyRepo.List()
	if err != nil {
		return nil, err
	}

	return companies, nil
}

// ExecuteListActive retrieves all active companies
func (uc *GetCompanyUseCase) ExecuteListActive() ([]*companyDomain.Company, error) {
	companies, err := uc.companyRepo.ListActive()
	if err != nil {
		return nil, err
	}

	return companies, nil
}