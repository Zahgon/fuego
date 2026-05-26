package handlers

import (
	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/crud-gorm/models"
)

// UserResources is used to inject rependencies into the handlers about the user queries.
type UserResources struct {
	UserQueries UserQueryInterface
}

type UserToCreate struct {
	Name  string `json:"name" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
}

type UserQueryInterface interface {
	GetUsers() ([]models.User, error)
	GetUserByID(id uint) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	CreateUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	DeleteUser(id uint) error
}

func (h *UserResources) GetUsers(c fuego.ContextNoBody) ([]models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *UserResources) GetUserByID(c fuego.ContextNoBody) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *UserResources) UpdateUser(c fuego.ContextWithBody[models.User]) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *UserResources) CreateUser(c fuego.ContextWithBody[UserToCreate]) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *UserResources) DeleteUser(c fuego.ContextNoBody) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}
