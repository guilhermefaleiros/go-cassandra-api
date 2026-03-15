package user

import (
	"context"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")
var ErrInvalidUserID = errors.New("invalid user id")

type Repository interface {
	FindAll(ctx context.Context) ([]User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	Create(ctx context.Context, user User) (*User, error)
	Update(ctx context.Context, user User) (*User, error)
	Delete(ctx context.Context, id string) error
}
