package command

import (
	"base-rest-app/internal/application/common"

	"github.com/google/uuid"
)

type UpdateUserCommand struct {
	IdempotencyKey string
	Id             uuid.UUID
	Name           string
}

type UpdateUserCommandResult struct {
	Result *common.UserResult
}
