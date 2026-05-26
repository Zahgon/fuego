package queries

import (
	"gorm.io/gorm"

	"github.com/go-fuego/fuego/examples/crud-gorm/models"
)

type UserQueries struct {
	DB *gorm.DB
}

func (q *UserQueries) GetUserByID(id uint) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *UserQueries) GetUserByEmail(email string) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *UserQueries) GetUsers() ([]models.User, error) { _ = "STUB: not implemented"; return nil, nil }

func (q *UserQueries) CreateUser(user *models.User) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *UserQueries) UpdateUser(user *models.User) (*models.User, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (q *UserQueries) DeleteUser(id uint) error { _ = "STUB: not implemented"; return nil }
