package user

// Repository defines the interface for user data operations
type Repository interface {
	Save(user *User) error
	GetByID(id string) (*User, error)
	GetByUsername(username string) (*User, error)
	Update(id string, user *UpdateUserRequest) (*User, error)
	Delete(id string) error
	List() ([]*User, error)
}
