package interfaces

import (
	"base-rest-api/internal/application/command"
	"base-rest-api/internal/application/query"

	"github.com/google/uuid"
)

type UserService interface {
	CreateUser(userCommand *command.CreateUserCommand) (*command.CreateUserCommandResult, error)
	FindAllUsers() (*query.UserQueryListResult, error)
	FindUserById(id uuid.UUID) (*query.UserQueryResult, error)
	UpdateUser(updateCommand *command.UpdateUserCommand) (*command.UpdateUserCommandResult, error)
	DeleteUser(id uuid.UUID) error
}
