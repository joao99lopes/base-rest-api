package response

import "time"

type UserResponse struct {
	Id        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ListUsersResponse struct {
	Users []*UserResponse
}
