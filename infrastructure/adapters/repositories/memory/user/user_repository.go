package user

import (
	"errors"
	"sync"

	userDomain "api-concentradora/core/domain/user"
)

// InMemoryUserRepository is an in-memory implementation of user repository
type InMemoryUserRepository struct {
	users map[string]*userDomain.User
	mutex sync.RWMutex
}

// NewInMemoryUserRepository creates a new instance of InMemoryUserRepository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]*userDomain.User),
		mutex: sync.RWMutex{},
	}
}

// Save stores a user in memory
func (r *InMemoryUserRepository) Save(user *userDomain.User) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.users[user.ID] = user
	return nil
}

// GetByID retrieves a user by ID
func (r *InMemoryUserRepository) GetByID(id string) (*userDomain.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, nil
	}

	// Return a copy to avoid external modifications
	userCopy := *user
	return &userCopy, nil
}

// GetByUsername retrieves a user by username
func (r *InMemoryUserRepository) GetByUsername(username string) (*userDomain.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, user := range r.users {
		if user.User == username {
			// Return a copy to avoid external modifications
			userCopy := *user
			return &userCopy, nil
		}
	}

	return nil, nil
}

// Update updates a user
func (r *InMemoryUserRepository) Update(id string, updateReq *userDomain.UpdateUserRequest) (*userDomain.User, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	// Update fields if provided
	if updateReq.User != "" {
		user.User = updateReq.User
	}
	if updateReq.Pass != "" {
		user.Pass = updateReq.Pass
	}
	if updateReq.Company != "" {
		user.Company = updateReq.Company
	}
	if updateReq.Rol != "" {
		user.Rol = updateReq.Rol
	}

	r.users[id] = user

	// Return a copy
	userCopy := *user
	return &userCopy, nil
}

// Delete removes a user
func (r *InMemoryUserRepository) Delete(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	_, exists := r.users[id]
	if !exists {
		return errors.New("user not found")
	}

	delete(r.users, id)
	return nil
}

// List returns all users
func (r *InMemoryUserRepository) List() ([]*userDomain.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var users []*userDomain.User
	for _, user := range r.users {
		// Return copies to avoid external modifications
		userCopy := *user
		users = append(users, &userCopy)
	}

	return users, nil
}
