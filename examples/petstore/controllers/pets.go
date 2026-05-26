package controller

import (
	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/petstore/models"
	"github.com/go-fuego/fuego/option"
	"github.com/go-fuego/fuego/param"
)

// default pagination options
var optionPagination = option.Group(
	option.QueryInt("per_page", "Number of items per page", param.Required()),
	option.QueryInt("page", "Page number", param.Default(1), param.Example("1st page", 1), param.Example("42nd page", 42), param.Example("100th page", 100)),
	option.ResponseHeader("Content-Range", "Total number of pets", param.StatusCodes(200, 206), param.Example("42 pets", "0-10/42")),
)

type PetsResources struct {
	PetsService PetsService
}

type PetsError struct {
	Err     error  `json:"-" xml:"-"`
	Message string `json:"message" xml:"message"`
}

var _ error = PetsError{}

func (e PetsError) Error() string { _ = "STUB: not implemented"; return "" }

func (rs PetsResources) Routes(s *fuego.Server) { _ = "STUB: not implemented"; return }

func (rs PetsResources) getAllPets(c fuego.ContextNoBody) ([]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// this shows a warning in the logs because "page-with-typo" is not a declared query param

type GenericInput[T any] struct {
	Thing string `json:"thing"`
	Data  T      `json:"data"`
}

func (rs PetsResources) genericRequestAndResponse(c fuego.ContextWithBody[GenericInput[models.Pets]]) (*models.BareSuccessResponse[models.Pets], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs PetsResources) getAllPetsWrapped(c fuego.ContextNoBody) (*models.BareSuccessResponse[[]models.Pets], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs PetsResources) getNestedWrapped(c fuego.ContextNoBody) (*models.BareSuccessResponse[models.BareSuccessResponse[models.Pets]], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs PetsResources) filterPets(c fuego.ContextNoBody) ([]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type FilterParams struct {
	Name        string `query:"name" description:"Filter by name" example:"cat name" default:"Felix"`
	YoungerThan int    `query:"younger_than" default:"5"`
	JustAnArray []int  `query:"just_an_array" example:"1,2,3" default:"4,5,6"`
}

func (rs PetsResources) filterPetsStronglyTyped(c fuego.ContextWithParams[FilterParams]) ([]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs PetsResources) getAllPetsByAge(c fuego.ContextNoBody) ([][]models.Pets, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (rs PetsResources) postPets(c fuego.ContextWithBody[models.PetsCreate]) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

func (rs PetsResources) getPets(c fuego.ContextNoBody) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

func (rs PetsResources) getPetByName(c fuego.ContextNoBody) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

func (rs PetsResources) putPets(c fuego.ContextWithBody[models.PetsUpdate]) (models.Pets, error) {
	_ = "STUB: not implemented"
	return *new(models.Pets), nil
}

func (rs PetsResources) deletePets(c fuego.ContextNoBody) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

type PetsFilter struct {
	Name        string
	YoungerThan int
}

type PetsService interface {
	GetPets(id string) (models.Pets, error)
	GetPetByName(name string) (models.Pets, error)
	CreatePets(models.PetsCreate) (models.Pets, error)
	GetAllPets() ([]models.Pets, error)
	FilterPets(PetsFilter) ([]models.Pets, error)
	GetAllPetsByAge() ([][]models.Pets, error)
	UpdatePets(id string, input models.PetsUpdate) (models.Pets, error)
	DeletePets(id string) (any, error)
}
