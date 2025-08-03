package mapper

import (
	"base-rest-app/internal/application/common"
	"base-rest-app/internal/interface/api/rest/dto/response"
)

func ToUserResponse(product *common.UserResult) *response.UserResponse {
	return &response.UserResponse{
		Id:        product.Id.String(),
		Name:      product.Name,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
	}
}

func ToUserListResponse(products []*common.UserResult) *response.ListUsersResponse {
	var responseList []*response.UserResponse

	for _, product := range products {
		responseList = append(responseList, ToUserResponse(product))
	}

	return &response.ListUsersResponse{Users: responseList}
}
