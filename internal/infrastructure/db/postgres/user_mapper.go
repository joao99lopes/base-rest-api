package postgres

import (
	"base-rest-app/internal/domain/entities"
)

// toDBUser maps domain User entity to DB persistence model.
func toDBUser(user *entities.ValidatedUser) *User {
	s := &User{
		Name: user.Name,
	}
	s.Id = user.Id

	return s
}

// fromDBUser maps DB persistence model to domain User entity.
func fromDBUser(dbUser *User) *entities.User {
	s := &entities.User{
		Name: dbUser.Name,
	}
	s.Id = dbUser.Id

	return s
}
