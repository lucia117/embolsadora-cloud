package user

import (
	"encoding/json"
	"net/http"
	"strings"

	userDomain "api-concentradora/core/domain/user"
	userUseCase "api-concentradora/core/usecase/user"
	"api-concentradora/infrastructure/entrypoints/handler/user/internal/models"
)

// Handler handles HTTP requests for user endpoints
type Handler struct {
	createUserUC *userUseCase.CreateUserUseCase
	getUserUC    *userUseCase.GetUserUseCase
	updateUserUC *userUseCase.UpdateUserUseCase
	deleteUserUC *userUseCase.DeleteUserUseCase
}

// NewHandler creates a new instance of Handler
func NewHandler(
	createUserUC *userUseCase.CreateUserUseCase,
	getUserUC *userUseCase.GetUserUseCase,
	updateUserUC *userUseCase.UpdateUserUseCase,
	deleteUserUC *userUseCase.DeleteUserUseCase,
) *Handler {
	return &Handler{
		createUserUC: createUserUC,
		getUserUC:    getUserUC,
		updateUserUC: updateUserUC,
		deleteUserUC: deleteUserUC,
	}
}

// HandleUsers handles user-related HTTP requests
func (h *Handler) HandleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		h.createUser(w, r)
	case http.MethodGet:
		h.getUsers(w, r)
	default:
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

// HandleUserByID handles user-related HTTP requests by ID
func (h *Handler) HandleUserByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	userID := strings.Split(path, "/")[0]

	if userID == "" {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_id", "User ID is required")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getUserByID(w, r, userID)
	case http.MethodPut:
		h.updateUser(w, r, userID)
	case http.MethodDelete:
		h.deleteUser(w, r, userID)
	default:
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_json", "Invalid JSON format")
		return
	}

	domainReq := &userDomain.CreateUserRequest{
		User:    req.User,
		Pass:    req.Pass,
		Company: req.Company,
		Rol:     req.Rol,
	}

	user, err := h.createUserUC.Execute(domainReq)
	if err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "create_failed", err.Error())
		return
	}

	response := models.UserResponse{
		ID:      user.ID,
		User:    user.User,
		Company: user.Company,
		Rol:     user.Rol,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) getUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.getUserUC.ExecuteList()
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, "get_failed", err.Error())
		return
	}

	var userResponses []models.UserResponse
	for _, user := range users {
		userResponses = append(userResponses, models.UserResponse{
			ID:      user.ID,
			User:    user.User,
			Company: user.Company,
			Rol:     user.Rol,
		})
	}

	response := models.ListUsersResponse{
		Users: userResponses,
		Count: len(userResponses),
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) getUserByID(w http.ResponseWriter, r *http.Request, userID string) {
	user, err := h.getUserUC.ExecuteByID(userID)
	if err != nil {
		if err.Error() == "user not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "user_not_found", "User not found")
		} else {
			h.sendErrorResponse(w, http.StatusInternalServerError, "get_failed", err.Error())
		}
		return
	}

	response := models.UserResponse{
		ID:      user.ID,
		User:    user.User,
		Company: user.Company,
		Rol:     user.Rol,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request, userID string) {
	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, "invalid_json", "Invalid JSON format")
		return
	}

	domainReq := &userDomain.UpdateUserRequest{
		User:    req.User,
		Pass:    req.Pass,
		Company: req.Company,
		Rol:     req.Rol,
	}

	user, err := h.updateUserUC.Execute(userID, domainReq)
	if err != nil {
		if err.Error() == "user not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "user_not_found", "User not found")
		} else {
			h.sendErrorResponse(w, http.StatusBadRequest, "update_failed", err.Error())
		}
		return
	}

	response := models.UserResponse{
		ID:      user.ID,
		User:    user.User,
		Company: user.Company,
		Rol:     user.Rol,
	}

	json.NewEncoder(w).Encode(response)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request, userID string) {
	err := h.deleteUserUC.Execute(userID)
	if err != nil {
		if err.Error() == "user not found" {
			h.sendErrorResponse(w, http.StatusNotFound, "user_not_found", "User not found")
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
