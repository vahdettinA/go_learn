package repositories

import (
	"petiverse_api/internal/core/domain"
	"petiverse_api/internal/core/ports"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PetRepository struct {
	db *gorm.DB
}

func NewPetRepository(db *gorm.DB) ports.PetRepository {
	return &PetRepository{db: db}
}

func (r *PetRepository) Create(pet *domain.Pet) error {
	return r.db.Create(pet).Error
}

func (r *PetRepository) GetByID(id uuid.UUID) (*domain.Pet, error) {
	var pet domain.Pet
	if err := r.db.First(&pet, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &pet, nil
}

func (r *PetRepository) GetByOwnerID(ownerID uuid.UUID) ([]domain.Pet, error) {
	var pets []domain.Pet
	if err := r.db.Where("owner_id = ?", ownerID).Find(&pets).Error; err != nil {
		return nil, err
	}
	return pets, nil
}

func (r *PetRepository) Update(pet *domain.Pet) error {
	return r.db.Save(pet).Error
}

func (r *PetRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Pet{}, "id = ?", id).Error
}
