package match

import (
	"context"
	"errors"
	"fmt"

	"github.com/xyzcorp/football-backend/internal/apperr"
	"github.com/xyzcorp/football-backend/internal/database"
	"github.com/xyzcorp/football-backend/internal/player"
)

type TeamChecker interface {
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

type PlayerLookup interface {
	TeamID(ctx context.Context, playerID int64) (int64, error)
}

type Service interface {
	Create(ctx context.Context, req CreateRequest) (*Match, error)
	GetByID(ctx context.Context, id int64) (*Match, error)
	List(ctx context.Context) ([]Match, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Match, error)
	Delete(ctx context.Context, id int64) error
	ReportResult(ctx context.Context, id int64, req ReportResultRequest) (*Match, error)
	Report(ctx context.Context, id int64) (*Report, error)
}

type service struct {
	repo    Repository
	teams   TeamChecker
	players PlayerLookup
}

func NewService(repo Repository, teams TeamChecker, players PlayerLookup) Service {
	return &service{repo: repo, teams: teams, players: players}
}

func (s *service) Create(ctx context.Context, req CreateRequest) (*Match, error) {
	if err := s.ensureTeamsExist(ctx, req.HomeTeamID, req.AwayTeamID); err != nil {
		return nil, err
	}
	m, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, mapWriteError(err)
	}
	return m, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*Match, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapReadError(err)
	}
	return m, nil
}

func (s *service) List(ctx context.Context) ([]Match, error) {
	return s.repo.List(ctx)
}

func (s *service) Update(ctx context.Context, id int64, req UpdateRequest) (*Match, error) {
	if err := s.ensureTeamsExist(ctx, req.HomeTeamID, req.AwayTeamID); err != nil {
		return nil, err
	}
	m, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperr.NotFound("match not found")
		}
		return nil, mapWriteError(err)
	}
	return m, nil
}

func (s *service) Delete(ctx context.Context, id int64) error {
	if err := s.repo.SoftDelete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return apperr.NotFound("match not found")
		}
		return err
	}
	return nil
}

func (s *service) ReportResult(ctx context.Context, id int64, req ReportResultRequest) (*Match, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapReadError(err)
	}
	if m.Status == StatusCompleted {
		return nil, apperr.Conflict("result for this match has already been reported")
	}

	homeScore, awayScore := 0, 0
	for i, g := range req.Goals {
		if g.TeamID != m.HomeTeamID && g.TeamID != m.AwayTeamID {
			return nil, apperr.BadRequest(fmt.Sprintf("goal %d: team does not belong to this match", i+1))
		}
		playerTeam, err := s.players.TeamID(ctx, g.PlayerID)
		if err != nil {
			if errors.Is(err, player.ErrNotFound) {
				return nil, apperr.BadRequest(fmt.Sprintf("goal %d: player does not exist", i+1))
			}
			return nil, err
		}
		if playerTeam != g.TeamID {
			return nil, apperr.BadRequest(fmt.Sprintf("goal %d: player does not belong to the scoring team", i+1))
		}
		if g.TeamID == m.HomeTeamID {
			homeScore++
		} else {
			awayScore++
		}
	}

	if err := s.repo.SaveResult(ctx, id, homeScore, awayScore, req.Goals); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *service) Report(ctx context.Context, id int64) (*Report, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, mapReadError(err)
	}

	goals, err := s.repo.Goals(ctx, id)
	if err != nil {
		return nil, err
	}
	topScorer, err := s.repo.TopScorer(ctx, id)
	if err != nil {
		return nil, err
	}
	homeWins, err := s.repo.CumulativeWins(ctx, id, m.HomeTeamID)
	if err != nil {
		return nil, err
	}
	awayWins, err := s.repo.CumulativeWins(ctx, id, m.AwayTeamID)
	if err != nil {
		return nil, err
	}

	report := &Report{
		MatchID:           m.ID,
		MatchDate:         m.MatchDate,
		MatchTime:         m.MatchTime,
		HomeTeam:          TeamScore{TeamID: m.HomeTeamID, Name: m.HomeTeamName, Score: m.HomeScore},
		AwayTeam:          TeamScore{TeamID: m.AwayTeamID, Name: m.AwayTeamName, Score: m.AwayScore},
		FinalScore:        fmt.Sprintf("%d - %d", m.HomeScore, m.AwayScore),
		Status:            m.Status,
		Result:            ResultStatus(m.HomeScore, m.AwayScore),
		TopScorer:         topScorer,
		HomeTeamTotalWins: homeWins,
		AwayTeamTotalWins: awayWins,
		Goals:             goals,
	}
	return report, nil
}

func (s *service) ensureTeamsExist(ctx context.Context, homeID, awayID int64) error {
	for _, id := range []int64{homeID, awayID} {
		exists, err := s.teams.ExistsByID(ctx, id)
		if err != nil {
			return err
		}
		if !exists {
			return apperr.BadRequest("one or more teams do not exist")
		}
	}
	return nil
}

func ResultStatus(homeScore, awayScore int) string {
	switch {
	case homeScore > awayScore:
		return "Tim Home Menang"
	case awayScore > homeScore:
		return "Tim Away Menang"
	default:
		return "Draw"
	}
}

func mapReadError(err error) error {
	if errors.Is(err, ErrNotFound) {
		return apperr.NotFound("match not found")
	}
	return err
}

func mapWriteError(err error) error {
	if database.IsForeignKeyViolation(err) {
		return apperr.BadRequest("one or more teams do not exist")
	}
	return err
}
