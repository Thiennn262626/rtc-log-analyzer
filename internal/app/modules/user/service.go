package user

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"rtc-log-analyzer/internal/model"
)

type Service interface {
	GetByID(ctx context.Context, id string) (UserResponse, error)
	List(ctx context.Context, limit, offset int64) (ListUsersResponse, error)
	Update(ctx context.Context, id string, req UpdateUserRequest) (UserResponse, error)
	Delete(ctx context.Context, id string) error
}

type service struct {
	repo Repository
	log  *slog.Logger
}

func NewService(repo Repository, log *slog.Logger) Service {
	return &service{repo: repo, log: log}
}

func (s *service) GetByID(ctx context.Context, id string) (UserResponse, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	return ToUserResponse(u), nil
}

func (s *service) List(ctx context.Context, limit, offset int64) (ListUsersResponse, error) {
	users, total, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return ListUsersResponse{}, err
	}
	items := make([]UserResponse, 0, len(users))
	for i := range users {
		items = append(items, ToUserResponse(&users[i]))
	}
	return ListUsersResponse{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateUserRequest) (UserResponse, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}

	if strings.TrimSpace(req.FullName) != "" {
		u.FullName = strings.TrimSpace(req.FullName)
	}
	if req.Role != "" {
		if req.Role != model.RoleAdmin && req.Role != model.RoleMember {
			return UserResponse{}, fmt.Errorf("%w: role must be admin or member", model.ErrBadRequest)
		}
		u.Role = req.Role
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, u); err != nil {
		return UserResponse{}, err
	}
	s.log.Info("user updated", "userId", id)
	return ToUserResponse(u), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.log.Info("user deleted", "userId", id)
	return nil
}
