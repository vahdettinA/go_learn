package services

import (
	"petiverse_api/internal/core/domain"
	"petiverse_api/internal/core/ports"

	"github.com/google/uuid"
)

type PetService struct {
	repo ports.PetRepository
}

func NewPetService(repo ports.PetRepository) ports.PetService {
	return &PetService{repo: repo}
}

func (s *PetService) CreatePet(name, species string, age int, ownerID uuid.UUID) (*domain.Pet, error) {
	pet := &domain.Pet{
		Name:    name,
		Species: species,
		Age:     age,
		OwnerID: ownerID,
	}
	if err := s.repo.Create(pet); err != nil {
		return nil, err
	}
	return pet, nil
}

func (s *PetService) GetPet(id uuid.UUID) (*domain.Pet, error) {
	return s.repo.GetByID(id)
}

func (s *PetService) GetUserPets(ownerID uuid.UUID) ([]domain.Pet, error) {
	return s.repo.GetByOwnerID(ownerID)
}

func (s *PetService) UpdatePet(id uuid.UUID, name, species string, age int) (*domain.Pet, error) {
	pet, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		pet.Name = name
	}
	if species != "" {
		pet.Species = species
	}
	if age > 0 {
		pet.Age = age
	}

	if err := s.repo.Update(pet); err != nil {
		return nil, err
	}

	return pet, nil
}

func (s *PetService) DeletePet(id uuid.UUID) error {
	return s.repo.Delete(id)
}
