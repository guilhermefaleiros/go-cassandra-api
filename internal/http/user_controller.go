package http

import (
	"errors"
	"go-cassandra-api/internal/user"
	"log/slog"
	nethttp "net/http"

	"github.com/labstack/echo/v5"
)

type UserController struct {
	userRepository user.Repository
}

type userRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUserController(userRepository user.Repository) UserController {
	return UserController{userRepository: userRepository}
}

func (u *UserController) Setup(e *echo.Echo) {
	e.GET("/users", u.FindAll)
	e.GET("/users/:id", u.FindByID)
	e.POST("/users", u.Create)
	e.PUT("/users/:id", u.Update)
	e.DELETE("/users/:id", u.Delete)
}

func (u *UserController) FindAll(c *echo.Context) error {
	users, err := u.userRepository.FindAll(c.Request().Context())
	if err != nil {
		slog.Error(err.Error())
		return c.JSON(nethttp.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(nethttp.StatusOK, users)
}

func (u *UserController) FindByID(c *echo.Context) error {
	userEntity, err := u.userRepository.FindByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return u.handleRepositoryError(c, err)
	}

	return c.JSON(nethttp.StatusOK, userEntity)
}

func (u *UserController) Create(c *echo.Context) error {
	var request userRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(nethttp.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	userEntity, err := request.toEntity()
	if err != nil {
		return c.JSON(nethttp.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	createdUser, err := u.userRepository.Create(c.Request().Context(), userEntity)
	if err != nil {
		return u.handleRepositoryError(c, err)
	}

	return c.JSON(nethttp.StatusCreated, createdUser)
}

func (u *UserController) Update(c *echo.Context) error {
	var request userRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(nethttp.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	userEntity, err := request.toEntity()
	if err != nil {
		return c.JSON(nethttp.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	userEntity.ID = c.Param("id")

	updatedUser, err := u.userRepository.Update(c.Request().Context(), userEntity)
	if err != nil {
		return u.handleRepositoryError(c, err)
	}

	return c.JSON(nethttp.StatusOK, updatedUser)
}

func (u *UserController) Delete(c *echo.Context) error {
	if err := u.userRepository.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return u.handleRepositoryError(c, err)
	}

	return c.NoContent(nethttp.StatusNoContent)
}

func (u *UserController) handleRepositoryError(c *echo.Context, err error) error {
	if errors.Is(err, user.ErrUserNotFound) {
		return c.JSON(nethttp.StatusNotFound, map[string]string{"error": err.Error()})
	}

	if errors.Is(err, user.ErrInvalidUserID) {
		return c.JSON(nethttp.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	slog.Error(err.Error())
	return c.JSON(nethttp.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func (r userRequest) toEntity() (user.User, error) {
	if r.Name == "" {
		return user.User{}, errors.New("name is required")
	}

	if r.Email == "" {
		return user.User{}, errors.New("email is required")
	}

	return user.User{
		Name:  r.Name,
		Email: r.Email,
	}, nil
}
