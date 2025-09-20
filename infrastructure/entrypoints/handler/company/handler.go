package company

import (
	"encoding/json"
	"net/http"
	"strings"

	companyDomain "api-concentradora/core/domain/company"
	companyUseCase "api-concentradora/core/usecase/company"
	"api-concentradora/infrastructure/entrypoints/handler/company/internal/models"
)

// Handler handles HTTP requests for company endpoints
type Handler struct {
	createCompanyUC *companyUseCase.CreateCompanyUseCase
	getCompanyUC    *companyUseCase.GetCompanyUseCase
	updateCompanyUC *companyUseCase.UpdateCompanyUseCase
	deleteCompanyUC *companyUseCase.DeleteCompanyUseCase
}

// NewHandler creates a new instance of Handler
func NewHandler(
	createCompanyUC *companyUseCase.CreateCompanyUseCase,
	getCompanyUC *companyUseCase.GetCompanyUseCase,
	updateCompanyUC *companyUseCase.UpdateCompanyUseCase,
	deleteCompanyUC *companyUseCase.DeleteCompanyUseCase,
) *Handler {
	return &Handler{
		createCompanyUC: createCompanyUC,
		getCompanyUC:    getCompanyUC,
		updateCompanyUC: updateCompanyUC,
		deleteCompanyUC: deleteCompanyUC,
	}
}

// HandleCompanies handles company-related HTTP requests
func (h *Handler) HandleCompanies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		h.createCompany(w, r)
	case http.MethodGet:
		h.getCompanies(w, r)
	default:
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

// HandleCompanyByID handles company-related HTTP requests by ID
func (h *Handler) HandleCompanyByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/companies/")
	companyID := strings.Split(path, "/")[0]

	if companyID == "" {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_id", "Company ID is required")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getCompanyByID(w, r, companyID)
	case http.MethodPut:
		h.updateCompany(w, r, companyID)
	case http.MethodDelete:
		h.deleteCompany(w, r, companyID)
	default:
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) createCompany(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_json", "Invalid JSON format")
		return
	}

	domainReq := &companyDomain.CreateCompanyRequest{
		Name:        req.Name,
		Description: req.Description,
		Address:     req.Address,
		Phone:       req.Phone,
		Email:       req.Email,
		Website:     req.Website,
	}

	company, err := h.createCompanyUC.Execute(domainReq)
	if err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}

	response := models.CompanyResponse{
		ID:          company.ID,
		Name:        company.Name,
		Description: company.Description,
		Address:     company.Address,
		Phone:       company.Phone,
		Email:       company.Email,
		Website:     company.Website,
		Active:      company.Active,
		CreatedAt:   company.CreatedAt,
		UpdatedAt:   company.UpdatedAt,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) getCompanies(w http.ResponseWriter, r *http.Request) {
	// Check if active filter is requested
	activeOnly := r.URL.Query().Get("active") == "true"
	
	var companies []*companyDomain.Company
	var err error
	
	if activeOnly {
		companies, err = h.getCompanyUC.ExecuteListActive()
	} else {
		companies, err = h.getCompanyUC.ExecuteList()
	}
	
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, "get_failed", err.Error())
		return
	}

	var companyResponses []models.CompanyResponse
	for _, company := range companies {
		companyResponses = append(companyResponses, models.CompanyResponse{
			ID:          company.ID,
			Name:        company.Name,
			Description: company.Description,
			Address:     company.Address,
			Phone:       company.Phone,
			Email:       company.Email,
			Website:     company.Website,
			Active:      company.Active,
			CreatedAt:   company.CreatedAt,
			UpdatedAt:   company.UpdatedAt,
		})
	}

	response := models.ListCompaniesResponse{
		Companies: companyResponses,
		Count:     len(companyResponses),
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) getCompanyByID(w http.ResponseWriter, r *http.Request, companyID string) {
	company, err := h.getCompanyUC.ExecuteByID(companyID)
	if err != nil {
		if err.Error() == "company not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "company_not_found", "Company not found")
		} else {
			h.sendErrorResponse(w, http.StatusInternalServerError, "get_failed", err.Error())
		}
		return
	}

	response := models.CompanyResponse{
		ID:          company.ID,
		Name:        company.Name,
		Description: company.Description,
		Address:     company.Address,
		Phone:       company.Phone,
		Email:       company.Email,
		Website:     company.Website,
		Active:      company.Active,
		CreatedAt:   company.CreatedAt,
		UpdatedAt:   company.UpdatedAt,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) updateCompany(w http.ResponseWriter, r *http.Request, companyID string) {
	var req models.UpdateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_json", "Invalid JSON format")
		return
	}

	domainReq := &companyDomain.UpdateCompanyRequest{
		Name:        req.Name,
		Description: req.Description,
		Address:     req.Address,
		Phone:       req.Phone,
		Email:       req.Email,
		Website:     req.Website,
		Active:      req.Active,
	}

	company, err := h.updateCompanyUC.Execute(companyID, domainReq)
	if err != nil {
		if err.Error() == "company not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "company_not_found", "Company not found")
		} else {
			h.sendErrorResponse(w, http.StatusBadRequest, "update_failed", err.Error())
		}
		return
	}

	response := models.CompanyResponse{
		ID:          company.ID,
		Name:        company.Name,
		Description: company.Description,
		Address:     company.Address,
		Phone:       company.Phone,
		Email:       company.Email,
		Website:     company.Website,
		Active:      company.Active,
		CreatedAt:   company.CreatedAt,
		UpdatedAt:   company.UpdatedAt,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) deleteCompany(w http.ResponseWriter, r *http.Request, companyID string) {
	err := h.deleteCompanyUC.Execute(companyID)
	if err != nil {
		if err.Error() == "company not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "company_not_found", "Company not found")
		} else {
			h.sendErrorResponse(w, http.StatusInternalServerError, "delete_failed", err.Error())
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) sendErrorResponse(w http.ResponseWriter, statusCode int, errorCode, message string) {
	w.WriteHeader(statusCode)
	response := models.ErrorResponse{
		Error:   errorCode,
		Message: message,
	}
	json.NewEncoder(w).Encode(response)
}
