package company

// Repository defines the interface for company data operations
type Repository interface {
	Save(company *Company) error
	GetByID(id string) (*Company, error)
	GetByName(name string) (*Company, error)
	Update(id string, company *UpdateCompanyRequest) (*Company, error)
	Delete(id string) error
	List() ([]*Company, error)
	ListActive() ([]*Company, error)
}