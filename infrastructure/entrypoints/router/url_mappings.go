package router

import (
	"net/http"
	"strings"
)

// SetupRoutes configures the URL mappings for all handlers
func SetupRoutes(container *HandlersContainer) *http.ServeMux {
	mux := http.NewServeMux()
	
	// User routes
	mux.HandleFunc("/api/users", container.UserHandler.HandleUsers)
	mux.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/users/") && len(strings.TrimPrefix(r.URL.Path, "/api/users/")) > 0 {
			container.UserHandler.HandleUserByID(w, r)
		} else {
			container.UserHandler.HandleUsers(w, r)
		}
	})
	
	// Company routes
	mux.HandleFunc("/api/companies", container.CompanyHandler.HandleCompanies)
	mux.HandleFunc("/api/companies/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/companies/") && len(strings.TrimPrefix(r.URL.Path, "/api/companies/")) > 0 {
			container.CompanyHandler.HandleCompanyByID(w, r)
		} else {
			container.CompanyHandler.HandleCompanies(w, r)
		}
	})
	
	return mux
}
