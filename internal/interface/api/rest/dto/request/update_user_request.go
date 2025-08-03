package request

import (
	"base-rest-app/internal/application/command"

	"github.com/google/uuid"
)

type UpdateUserRequest struct {
	IdempotencyKey string    `json:"idempotency_key"`
	Id             uuid.UUID `json:"Id"`
	Name           string    `json:"Name"`
}

func (req *UpdateUserRequest) ToUpdateUserCommand() (*command.UpdateUserCommand, error) {
	return &command.UpdateUserCommand{
		IdempotencyKey: req.IdempotencyKey,
		Id:             req.Id,
		Name:           req.Name,
	}, nil
}
