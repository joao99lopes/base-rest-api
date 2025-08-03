package command

import "base-rest-api/internal/application/common"

type CreateUserCommand struct {
	IdempotencyKey string
	Name           string
}

type CreateUserCommandResult struct {
	Result *common.UserResult
}
