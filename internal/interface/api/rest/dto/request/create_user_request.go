package request

import "base-rest-app/internal/application/command"

type CreateUserRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	Name           string `json:"Name"`
}

func (req *CreateUserRequest) ToCreateUserCommand() (*command.CreateUserCommand, error) {
	return &command.CreateUserCommand{
		IdempotencyKey: req.IdempotencyKey,
		Name:           req.Name,
	}, nil
}
