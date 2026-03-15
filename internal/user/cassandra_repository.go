package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	gocql "github.com/apache/cassandra-gocql-driver/v2"
)

type CassandraRepository struct {
	session *gocql.Session
}

func NewCassandraRepository(session *gocql.Session) *CassandraRepository {
	return &CassandraRepository{session: session}
}

func (r *CassandraRepository) FindAll(ctx context.Context) ([]User, error) {
	iter := r.session.Query(
		"SELECT id, name, email, created_at FROM users",
	).WithContext(ctx).Iter()

	users := make([]User, 0)
	scanner := iter.Scanner()

	for scanner.Next() {
		var (
			id        gocql.UUID
			name      string
			email     string
			createdAt time.Time
		)

		if err := scanner.Scan(&id, &name, &email, &createdAt); err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}

		users = append(users, User{
			ID:        id.String(),
			Name:      name,
			Email:     email,
			CreatedAt: createdAt,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}

	if err := iter.Close(); err != nil {
		return nil, fmt.Errorf("failed to close users iterator: %w", err)
	}

	return users, nil
}

func (r *CassandraRepository) FindByID(ctx context.Context, id string) (*User, error) {
	userID, err := gocql.ParseUUID(id)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	var (
		name      string
		email     string
		createdAt time.Time
	)

	err = r.session.Query(
		"SELECT name, email, created_at FROM users WHERE id = ? LIMIT 1",
		userID,
	).WithContext(ctx).Scan(&name, &email, &createdAt)
	if err != nil {
		if errors.Is(err, gocql.ErrNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to find user by id: %w", err)
	}

	return &User{
		ID:        userID.String(),
		Name:      name,
		Email:     email,
		CreatedAt: createdAt,
	}, nil
}

func (r *CassandraRepository) Create(ctx context.Context, user User) (*User, error) {
	userID, err := parseOrGenerateUUID(user.ID)
	if err != nil {
		return nil, err
	}

	createdAt := user.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	if err := r.session.Query(
		"INSERT INTO users (id, name, email, created_at) VALUES (?, ?, ?, ?)",
		userID,
		user.Name,
		user.Email,
		createdAt,
	).WithContext(ctx).Exec(); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &User{
		ID:        userID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: createdAt,
	}, nil
}

func (r *CassandraRepository) Update(ctx context.Context, user User) (*User, error) {
	existing, err := r.FindByID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if user.CreatedAt.IsZero() {
		user.CreatedAt = existing.CreatedAt
	}

	userID, err := gocql.ParseUUID(user.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	if err := r.session.Query(
		"UPDATE users SET name = ?, email = ?, created_at = ? WHERE id = ?",
		user.Name,
		user.Email,
		user.CreatedAt,
		userID,
	).WithContext(ctx).Exec(); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &User{
		ID:        userID.String(),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (r *CassandraRepository) Delete(ctx context.Context, id string) error {
	userID, err := gocql.ParseUUID(id)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}

	if err := r.session.Query(
		"DELETE FROM users WHERE id = ?",
		userID,
	).WithContext(ctx).Exec(); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func parseOrGenerateUUID(id string) (gocql.UUID, error) {
	if id == "" {
		return gocql.TimeUUID(), nil
	}

	parsedID, err := gocql.ParseUUID(id)
	if err != nil {
		return gocql.UUID{}, fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	return parsedID, nil
}
