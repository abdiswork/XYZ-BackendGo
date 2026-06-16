package player

import (
	"context"
	"errors"

	"github.com/xyzcorp/football-backend/internal/apperr"
	"github.com/xyzcorp/football-backend/internal/database"
)

type TeamChecker interface {
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

type Service interface {
	Create(ctx context.Context, req CreateRequest) (*Player, error)
	GetByID(ctx context.Context, id int64) (*Player, error)
	List(ctx context.Context, teamID *int64) ([]Player, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Player, error)
	Delete(ctx context.Context, id int64) error
}

type service struct {
	repo  Repository
	teams TeamChecker
}

func NewService(repo Repository, teams TeamChecker) Service {
	return &service{repo: repo, teams: teams}
}

func (s *service) Create(ctx context.Context, req CreateRequest) (*Player, error) {
	if err := s.ensureTeamExists(ctx, req.TeamID); err != nil {
		return nil, err
	}
	p, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, mapWriteError(err)
	}
	return p, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*Player, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("player not found")
		}
		return nil, err
	}
	return p, nil
}

func (s *service) List(ctx context.Context, teamID *int64) ([]Player, error) {
	return s.repo.List(ctx, teamID)
}

func (s *service) Update(ctx context.Context, id int64, req UpdateRequest) (*Player, error) {
	if err := s.ensureTeamExists(ctx, req.TeamID); err != nil {
		return nil, err
	}
	p, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("player not found")
		}
		return nil, mapWriteError(err)
	}
	return p, nil
}

func (s *service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound("player not found")
		}
		return err
	}
	return nil
}

func (s *service) ensureTeamExists(ctx context.Context, teamID int64) error {
	exists, err := s.teams.ExistsByID(ctx, teamID)
	if err != nil {
		return err
	}
	if !exists {
		return apperr.BadRequest("team does not exist")
	}
	return nil
}

func mapWriteError(err error) error {
	if database.IsUniqueViolation(err) {
		return apperr.Conflict("jersey number already used by another player in this team")
	}
	if database.IsForeignKeyViolation(err) {
		return apperr.BadRequest("team does not exist")
	}
	return err
}
