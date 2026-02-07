package ports

import (
	"petiverse_api/internal/core/domain"

	"github.com/google/uuid"
)

type PetRepository interface {
	Create(pet *domain.Pet) error
	GetByID(id uuid.UUID) (*domain.Pet, error)
	GetByOwnerID(ownerID uuid.UUID) ([]domain.Pet, error)
	Update(pet *domain.Pet) error
	Delete(id uuid.UUID) error
}

type PetService interface {
	CreatePet(name, species string, age int, ownerID uuid.UUID) (*domain.Pet, error)
	GetPet(id uuid.UUID) (*domain.Pet, error)
	GetUserPets(ownerID uuid.UUID) ([]domain.Pet, error)
	UpdatePet(id uuid.UUID, name, species string, age int) (*domain.Pet, error)
	DeletePet(id uuid.UUID) error
}
