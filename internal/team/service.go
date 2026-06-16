package team

import (
	"context"
	"errors"

	"github.com/xyzcorp/football-backend/internal/apperr"
	"github.com/xyzcorp/football-backend/internal/database"
)

type Service interface {
	Create(ctx context.Context, req CreateRequest) (*Team, error)
	GetByID(ctx context.Context, id int64) (*Team, error)
	List(ctx context.Context) ([]Team, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Team, error)
	UpdateLogo(ctx context.Context, id int64, logoURL string) (*Team, error)
	Delete(ctx context.Context, id int64) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req CreateRequest) (*Team, error) {
	t, err := s.repo.Create(ctx, req)
	if err != nil {
		if database.IsUniqueViolation(err) {
			return nil, apperr.Conflict("a team with this name already exists")
		}
		return nil, err
	}
	return t, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*Team, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("team not found")
		}
		return nil, err
	}
	return t, nil
}

func (s *service) List(ctx context.Context) ([]Team, error) {
	return s.repo.List(ctx)
}

func (s *service) Update(ctx context.Context, id int64, req UpdateRequest) (*Team, error) {
	t, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("team not found")
		}
		if database.IsUniqueViolation(err) {
			return nil, apperr.Conflict("a team with this name already exists")
		}
		return nil, err
	}
	return t, nil
}

func (s *service) UpdateLogo(ctx context.Context, id int64, logoURL string) (*Team, error) {
	t, err := s.repo.UpdateLogo(ctx, id, logoURL)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("team not found")
		}
		return nil, err
	}
	return t, nil
}

func (s *service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound("team not found")
		}
		return err
	}
	return nil
}
