package router

import (
	"fmt"
	"net/http"
)

// WebApplication represents the web application
type WebApplication struct {
	Server *http.Server
	Mux    *http.ServeMux
}

// NewWebApplication creates a new web application instance
func NewWebApplication(container *HandlersContainer) *WebApplication {
	mux := SetupRoutes(container)
	
	return &WebApplication{
		Server: &http.Server{
			Addr:    ":8080",
			Handler: mux,
		},
		Mux: mux,
	}
}

// Start starts the web application
func (wa *WebApplication) Start() error {
	fmt.Println("Starting server on :8080")
	return wa.Server.ListenAndServe()
}
