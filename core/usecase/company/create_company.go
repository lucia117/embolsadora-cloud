package company

import (
	"errors"
	"time"
	"github.com/google/uuid"
	companyDomain "api-concentradora/core/domain/company"
)

// CreateCompanyUseCase handles the creation of new companies
type CreateCompanyUseCase struct {
	companyRepo companyDomain.Repository
}

// NewCreateCompanyUseCase creates a new instance of CreateCompanyUseCase
func NewCreateCompanyUseCase(companyRepo companyDomain.Repository) *CreateCompanyUseCase {
	return &CreateCompanyUseCase{
		companyRepo: companyRepo,
	}
}

// Execute creates a new company
func (uc *CreateCompanyUseCase) Execute(req *companyDomain.CreateCompanyRequest) (*companyDomain.Company, error) {
	if req.Name == "" {
		return nil, errors.New("company name is required")
	}
	if req.Email == "" {
		return nil, errors.New("company email is required")
	}

	// Check if company already exists
	existingCompany, _ := uc.companyRepo.GetByName(req.Name)
	if existingCompany != nil {
		return nil, errors.New("company already exists")
	}

	now := time.Now()
	
	// Create new company
	company := &companyDomain.Company{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Address:     req.Address,
		Phone:       req.Phone,
		Email:       req.Email,
		Website:     req.Website,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := uc.companyRepo.Save(company)
	if err != nil {
		return nil, err
	}

	return company, nil
}