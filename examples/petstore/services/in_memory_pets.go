package services

import (
	controller "github.com/go-fuego/fuego/examples/petstore/controllers"
	"github.com/go-fuego/fuego/examples/petstore/models"
)

func NewInMemoryPetsService() *InMemoryPetsService { _ = "STUB: not implemented"; return nil }

type InMemoryPetsService struct {
	Pets []models.Pets
	Incr *int
}

// FilterPets implements controller.PetsService.
func (petService *InMemoryPetsService) FilterPets(filter controller.PetsFilter) ([]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetPetByName implements controller.PetsService.
func (petService *InMemoryPetsService) GetPetByName(name string) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

// CreatePets implements controller.PetsService.
func (petService *InMemoryPetsService) CreatePets(c models.PetsCreate) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

// DeletePets implements controller.PetsService.
func (petService *InMemoryPetsService) DeletePets(id string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

// GetAllPets implements controller.PetsService.
func (petService *InMemoryPetsService) GetAllPets() ([]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil,

		// GetAllPetsByAge implements controller.PetsService.
		nil
}

func (petService *InMemoryPetsService) GetAllPetsByAge() ([][]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetPets implements controller.PetsService.
func (petService *InMemoryPetsService) GetPets(id string) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

// UpdatePets implements controller.PetsService.
func (petService *InMemoryPetsService) UpdatePets(id string, input models.PetsUpdate) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

var _ controller.PetsService = &InMemoryPetsService{}
