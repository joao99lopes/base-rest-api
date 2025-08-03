package rest

import (
	"net/http"

	"base-rest-app/internal/application/interfaces"
	"base-rest-app/internal/interface/api/rest/dto/mapper"
	"base-rest-app/internal/interface/api/rest/dto/request"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type UserController struct {
	service interfaces.UserService
}

func NewUserController(e *echo.Echo, service interfaces.UserService) *UserController {
	controller := &UserController{
		service: service,
	}

	e.POST("/api/v1/users", controller.CreateUserController)
	e.GET("/api/v1/users", controller.GetAllUsersController)
	e.GET("/api/v1/users/:id", controller.GetUserByIdController)
	e.PUT("/api/v1/users", controller.PutUserController)
	e.DELETE("/api/v1/users/:id", controller.DeleteUserController)

	return controller
}

func (sc *UserController) CreateUserController(c echo.Context) error {
	var createUserRequest request.CreateUserRequest

	if err := c.Bind(&createUserRequest); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Failed to parse request body",
		})
	}

	userCommand, err := createUserRequest.ToCreateUserCommand()
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user Id format",
		})
	}

	commandResult, err := sc.service.CreateUser(userCommand)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to create user",
		})
	}

	response := mapper.ToUserResponse(commandResult.Result)

	return c.JSON(http.StatusCreated, response)
}

func (sc *UserController) GetAllUsersController(c echo.Context) error {
	users, err := sc.service.FindAllUsers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch users",
		})
	}

	response := mapper.ToUserListResponse(users.Result)

	return c.JSON(http.StatusOK, response)
}

func (sc *UserController) GetUserByIdController(c echo.Context) error {
	// Hack: split the Id from the URL
	// For some reason c.Param("id") doesn't work here
	idRaw := c.Request().URL.Path[len("/api/v1/users/"):]

	id, err := uuid.Parse(idRaw)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user Id format",
		})
	}

	user, err := sc.service.FindUserById(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch user",
		})
	}

	if user == nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "User not found",
		})
	}

	response := mapper.ToUserResponse(user.Result)

	return c.JSON(http.StatusOK, response)
}

func (sc *UserController) PutUserController(c echo.Context) error {
	var updateUserRequest request.UpdateUserRequest

	if err := c.Bind(&updateUserRequest); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Failed to parse request body",
		})
	}

	updateUserCommand, err := updateUserRequest.ToUpdateUserCommand()
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user Id format",
		})
	}

	commandResult, err := sc.service.UpdateUser(updateUserCommand)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to update user",
		})
	}

	response := mapper.ToUserResponse(commandResult.Result)

	return c.JSON(http.StatusOK, response)
}

func (sc *UserController) DeleteUserController(c echo.Context) error {
	// Hack: split the Id from the URL
	// For some reason c.Param("id") doesn't work here
	idRaw := c.Request().URL.Path[len("/api/v1/users/"):]

	id, err := uuid.Parse(idRaw)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid user Id format",
		})
	}

	err = sc.service.DeleteUser(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to delete user",
		})
	}

	return c.NoContent(http.StatusNoContent)
}
