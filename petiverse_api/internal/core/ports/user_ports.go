package ports

import (
	"petiverse_api/internal/core/domain"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(user *domain.User) error
	GetByID(id uuid.UUID) (*domain.User, error)
	GetByEmail(email string) (*domain.User, error)
	Update(user *domain.User) error
	Delete(id uuid.UUID) error
}

type UserService interface {
	Register(name, email, password string) (*domain.User, error)
	Login(email, password string) (*domain.User, string, error) // Returns JWT token
	GetUser(id uuid.UUID) (*domain.User, error)
	UpdateUser(id uuid.UUID, name, email string) (*domain.User, error)
	DeleteUser(id uuid.UUID) error
}
