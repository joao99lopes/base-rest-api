package repositories

import (
	"base-rest-api/internal/domain/entities"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(seller *entities.ValidatedUser) (*entities.User, error)
	FindById(id uuid.UUID) (*entities.User, error)
	FindAll() ([]*entities.User, error)
	Update(seller *entities.ValidatedUser) (*entities.User, error)
	Delete(id uuid.UUID) error
}
