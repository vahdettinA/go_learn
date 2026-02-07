package handlers

import (
	"petiverse_api/internal/core/domain"
	"petiverse_api/internal/core/ports"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PetHandler struct {
	service ports.PetService
}

func NewPetHandler(service ports.PetService) *PetHandler {
	return &PetHandler{service: service}
}

type CreatePetRequest struct {
	Name    string    `json:"name"`
	Species string    `json:"species"`
	Age     int       `json:"age"`
	OwnerID uuid.UUID `json:"owner_id"`
}

// CreatePet godoc
// @Summary Create a new pet
// @Description Add a new pet to the system
// @Tags pets
// @Accept json
// @Produce json
// @Param pet body handlers.CreatePetRequest true "Pet Data"
// @Security BearerAuth
// @Success 201 {object} domain.Pet
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /pets [post]
func (h *PetHandler) CreatePet(c *fiber.Ctx) error {
	var req CreatePetRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var pet *domain.Pet
	var err error
	pet, err = h.service.CreatePet(req.Name, req.Species, req.Age, req.OwnerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(pet)
}

// GetPet godoc
// @Summary Get pet by ID
// @Description Get details of a specific pet
// @Tags pets
// @Accept json
// @Produce json
// @Param id path string true "Pet ID"
// @Security BearerAuth
// @Success 200 {object} domain.Pet
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /pets/{id} [get]
func (h *PetHandler) GetPet(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}

	pet, err := h.service.GetPet(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Pet not found"})
	}
	return c.JSON(pet)
}

// GetUserPets godoc
// @Summary Get pets of a user
// @Description Retrieve all pets owned by a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Security BearerAuth
// @Success 200 {array} domain.Pet
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /users/{id}/pets [get]
func (h *PetHandler) GetUserPets(c *fiber.Ctx) error {
	idParam := c.Params("id")
	ownerID, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}

	pets, err := h.service.GetUserPets(ownerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(pets)
}

func (h *PetHandler) UpdatePet(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}

	type UpdatePetRequest struct {
		Name    string `json:"name"`
		Species string `json:"species"`
		Age     int    `json:"age"`
	}
	var req UpdatePetRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	pet, err := h.service.UpdatePet(id, req.Name, req.Species, req.Age)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(pet)
}

func (h *PetHandler) DeletePet(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}

	if err := h.service.DeletePet(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
