package services

import (
	"context"
	"encoding/json"
	"errors"

	"base-rest-app/internal/application/command"
	"base-rest-app/internal/application/interfaces"
	"base-rest-app/internal/application/mapper"
	"base-rest-app/internal/application/query"
	"base-rest-app/internal/domain/entities"
	"base-rest-app/internal/domain/repositories"

	"github.com/google/uuid"
)

type UserService struct {
	repo            repositories.UserRepository
	idempotencyRepo repositories.IdempotencyRepository
}

// NewUserService - Constructor for the service
func NewUserService(repo repositories.UserRepository, idempotencyRepo repositories.IdempotencyRepository) interfaces.UserService {
	return &UserService{
		repo:            repo,
		idempotencyRepo: idempotencyRepo,
	}
}

// CreateUser saves a new user
func (s *UserService) CreateUser(userCommand *command.CreateUserCommand) (*command.CreateUserCommandResult, error) {
	ctx := context.Background()

	// Check idempotency key
	if userCommand.IdempotencyKey != "" {
		existingRecord, err := s.idempotencyRepo.FindByKey(ctx, userCommand.IdempotencyKey)
		if err != nil {
			return nil, err
		}

		if existingRecord != nil {
			// Return cached response
			var result command.CreateUserCommandResult
			if err := json.Unmarshal([]byte(existingRecord.Response), &result); err != nil {
				return nil, err
			}
			return &result, nil
		}
	}

	// Create idempotency record
	var idempotencyRecord *entities.IdempotencyRecord
	if userCommand.IdempotencyKey != "" {
		requestJSON, _ := json.Marshal(userCommand)
		idempotencyRecord = entities.NewIdempotencyRecord(userCommand.IdempotencyKey, string(requestJSON))
	}

	var newUser = entities.NewUser(userCommand.Name)

	validatedUser, err := entities.NewValidatedUser(newUser)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.Create(validatedUser)
	if err != nil {
		return nil, err
	}

	result := command.CreateUserCommandResult{
		Result: mapper.NewUserResultFromValidatedEntity(validatedUser),
	}

	// Store response in idempotency record
	if idempotencyRecord != nil {
		responseJSON, _ := json.Marshal(result)
		idempotencyRecord.SetResponse(string(responseJSON), 200)
		_, err = s.idempotencyRepo.Create(ctx, idempotencyRecord)
		if err != nil {
			// Log error but don't fail the operation
			// In production, you might want to handle this differently
		}
	}

	return &result, nil
}

// FindAllUsers fetches all users
func (s *UserService) FindAllUsers() (*query.UserQueryListResult, error) {
	storedUsers, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	var queryResult query.UserQueryListResult
	for _, user := range storedUsers {
		queryResult.Result = append(queryResult.Result, mapper.NewUserResultFromEntity(user))
	}

	return &queryResult, nil
}

// FindUserById fetches a specific user by Id
func (s *UserService) FindUserById(id uuid.UUID) (*query.UserQueryResult, error) {
	storedUser, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	var queryResult query.UserQueryResult
	queryResult.Result = mapper.NewUserResultFromEntity(storedUser)

	return &queryResult, nil
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(updateCommand *command.UpdateUserCommand) (*command.UpdateUserCommandResult, error) {
	ctx := context.Background()

	// Check idempotency key
	if updateCommand.IdempotencyKey != "" {
		existingRecord, err := s.idempotencyRepo.FindByKey(ctx, updateCommand.IdempotencyKey)
		if err != nil {
			return nil, err
		}

		if existingRecord != nil {
			// Return cached response
			var result command.UpdateUserCommandResult
			if err := json.Unmarshal([]byte(existingRecord.Response), &result); err != nil {
				return nil, err
			}
			return &result, nil
		}
	}

	// Create idempotency record
	var idempotencyRecord *entities.IdempotencyRecord
	if updateCommand.IdempotencyKey != "" {
		requestJSON, _ := json.Marshal(updateCommand)
		idempotencyRecord = entities.NewIdempotencyRecord(updateCommand.IdempotencyKey, string(requestJSON))
	}

	user, err := s.repo.FindById(updateCommand.Id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	if err := user.UpdateName(updateCommand.Name); err != nil {
		return nil, err
	}

	validatedUpdatedUser, err := entities.NewValidatedUser(user)
	if err != nil {
		return nil, err
	}

	_, err = s.repo.Update(validatedUpdatedUser)
	if err != nil {
		return nil, err
	}

	result := command.UpdateUserCommandResult{
		Result: mapper.NewUserResultFromEntity(user),
	}

	// Store response in idempotency record
	if idempotencyRecord != nil {
		responseJSON, _ := json.Marshal(result)
		idempotencyRecord.SetResponse(string(responseJSON), 200)
		_, err = s.idempotencyRepo.Create(ctx, idempotencyRecord)
		if err != nil {
			// Log error but don't fail the operation
			// In production, you might want to handle this differently
		}
	}

	return &result, nil
}

func (s *UserService) DeleteUser(id uuid.UUID) error {
	return s.repo.Delete(id)
}
