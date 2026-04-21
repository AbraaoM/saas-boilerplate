package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

// ErrSelfDelete is returned when a user tries to delete its own account.
var ErrSelfDelete = errors.New("cannot delete own account")

// UserService contains business rules for user lifecycle management.
type UserService struct {
	Users repository.UserRepository
}

// CreateUserInput contains the data to create a user.
type CreateUserInput struct {
	Email    string
	Name     string
	Password string
	RoleIDs  []int64
}

// UpdateUserInput contains mutable user data.
type UpdateUserInput struct {
	ID       int64
	Email    string
	Name     string
	Password string // optional
	RoleIDs  []int64
}

func (s *UserService) ListWithRoles(ctx context.Context) ([]model.User, error) {
	users, err := s.Users.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if err := s.Users.LoadRoles(ctx, &users[i]); err != nil {
			return nil, err
		}
	}
	return users, nil
}

func (s *UserService) Create(ctx context.Context, in CreateUserInput) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &model.User{
		Email:        in.Email,
		Name:         in.Name,
		PasswordHash: string(hash),
	}
	if err := s.Users.Create(ctx, u); err != nil {
		return nil, err
	}
	if err := s.Users.SetRoles(ctx, u.ID, in.RoleIDs); err != nil {
		return nil, err
	}
	if err := s.Users.LoadRoles(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) Update(ctx context.Context, in UpdateUserInput) (*model.User, error) {
	u, err := s.Users.FindByID(ctx, in.ID)
	if err != nil {
		return nil, err
	}

	u.Email = in.Email
	u.Name = in.Name
	if in.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		u.PasswordHash = string(hash)
	}

	if err := s.Users.Update(ctx, u); err != nil {
		return nil, err
	}
	if err := s.Users.SetRoles(ctx, u.ID, in.RoleIDs); err != nil {
		return nil, err
	}
	if err := s.Users.LoadRoles(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) Delete(ctx context.Context, targetID, actorID int64) error {
	if targetID == actorID {
		return ErrSelfDelete
	}
	return s.Users.Delete(ctx, targetID)
}
