package command

import "base-rest-app/internal/application/common"

type CreateUserCommand struct {
	IdempotencyKey string
	Name           string
}

type CreateUserCommandResult struct {
	Result *common.UserResult
}
