package mapper

import (
	"base-rest-app/internal/application/common"
	"base-rest-app/internal/domain/entities"
)

func NewUserResultFromValidatedEntity(seller *entities.ValidatedUser) *common.UserResult {
	return NewUserResultFromEntity(&seller.User)
}

func NewUserResultFromEntity(seller *entities.User) *common.UserResult {
	if seller == nil {
		return nil
	}

	return &common.UserResult{
		Id:        seller.Id,
		Name:      seller.Name,
		CreatedAt: seller.CreatedAt,
		UpdatedAt: seller.UpdatedAt,
	}
}
