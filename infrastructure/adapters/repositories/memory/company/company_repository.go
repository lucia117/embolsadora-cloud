package company

import (
	"errors"
	"sync"

	companyDomain "api-concentradora/core/domain/company"
)

// InMemoryCompanyRepository is an in-memory implementation of company repository
type InMemoryCompanyRepository struct {
	companies map[string]*companyDomain.Company
	mutex     sync.RWMutex
}

// NewInMemoryCompanyRepository creates a new instance of InMemoryCompanyRepository
func NewInMemoryCompanyRepository() *InMemoryCompanyRepository {
	return &InMemoryCompanyRepository{
		companies: make(map[string]*companyDomain.Company),
		mutex:     sync.RWMutex{},
	}
}

// Save stores a company in memory
func (r *InMemoryCompanyRepository) Save(company *companyDomain.Company) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.companies[company.ID] = company
	return nil
}

// GetByID retrieves a company by ID
func (r *InMemoryCompanyRepository) GetByID(id string) (*companyDomain.Company, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	company, exists := r.companies[id]
	if !exists {
		return nil, nil
	}

	// Return a copy to avoid external modifications
	companyCopy := *company
	return &companyCopy, nil
}

// GetByName retrieves a company by name
func (r *InMemoryCompanyRepository) GetByName(name string) (*companyDomain.Company, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, company := range r.companies {
		if company.Name == name {
			// Return a copy to avoid external modifications
			companyCopy := *company
			return &companyCopy, nil
		}
	}

	return nil, nil
}

// Update updates a company
func (r *InMemoryCompanyRepository) Update(id string, updateReq *companyDomain.UpdateCompanyRequest) (*companyDomain.Company, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	company, exists := r.companies[id]
	if !exists {
		return nil, errors.New("company not found")
	}

	// Update fields if provided
	if updateReq.Name != "" {
		company.Name = updateReq.Name
	}
	if updateReq.Description != "" {
		company.Description = updateReq.Description
	}
	if updateReq.Address != "" {
		company.Address = updateReq.Address
	}
	if updateReq.Phone != "" {
		company.Phone = updateReq.Phone
	}
	if updateReq.Email != "" {
		company.Email = updateReq.Email
	}
	if updateReq.Website != "" {
		company.Website = updateReq.Website
	}
	if updateReq.Active != nil {
		company.Active = *updateReq.Active
	}

	r.companies[id] = company

	// Return a copy
	companyCopy := *company
	return &companyCopy, nil
}

// Delete removes a company
func (r *InMemoryCompanyRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, exists := r.companies[id]
	if !exists {
		return errors.New("company not found")
	}

	delete(r.companies, id)
	return nil
}

// List returns all companies
func (r *InMemoryCompanyRepository) List() ([]*companyDomain.Company, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var companies []*companyDomain.Company
	for _, company := range r.companies {
		// Return copies to avoid external modifications
		companyCopy := *company
		companies = append(companies, &companyCopy)
	}

	return companies, nil
}

// ListActive returns all active companies
func (r *InMemoryCompanyRepository) ListActive() ([]*companyDomain.Company, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var companies []*companyDomain.Company
	for _, company := range r.companies {
		if company.Active {
			// Return copies to avoid external modifications
			companyCopy := *company
			companies = append(companies, &companyCopy)
		}
	}

	return companies, nil
}
