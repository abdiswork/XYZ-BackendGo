package match

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("match not found")

type Repository interface {
	Create(ctx context.Context, req CreateRequest) (*Match, error)
	GetByID(ctx context.Context, id int64) (*Match, error)
	List(ctx context.Context) ([]Match, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Match, error)
	SoftDelete(ctx context.Context, id int64) error
	SaveResult(ctx context.Context, matchID int64, homeScore, awayScore int, goals []GoalInput) error
	Goals(ctx context.Context, matchID int64) ([]Goal, error)
	TopScorer(ctx context.Context, matchID int64) (*TopScorer, error)
	CumulativeWins(ctx context.Context, matchID, teamID int64) (int, error)
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

const selectMatch = `
	SELECT m.id,
		to_char(m.match_date, 'YYYY-MM-DD') AS match_date,
		to_char(m.match_time, 'HH24:MI') AS match_time,
		m.home_team_id, m.away_team_id,
		ht.name AS home_team_name, awt.name AS away_team_name,
		m.status, m.home_score, m.away_score, m.created_at, m.updated_at
	FROM matches m
	JOIN teams ht ON ht.id = m.home_team_id
	JOIN teams awt ON awt.id = m.away_team_id`

func (r *repository) Create(ctx context.Context, req CreateRequest) (*Match, error) {
	const q = `
		INSERT INTO matches (match_date, match_time, home_team_id, away_team_id)
		VALUES ($1::date, $2::time, $3, $4)
		RETURNING id`
	var id int64
	if err := r.db.GetContext(ctx, &id, q, req.MatchDate, req.MatchTime, req.HomeTeamID, req.AwayTeamID); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *repository) GetByID(ctx context.Context, id int64) (*Match, error) {
	var m Match
	if err := r.db.GetContext(ctx, &m, selectMatch+` WHERE m.id = $1 AND m.deleted_at IS NULL`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *repository) List(ctx context.Context) ([]Match, error) {
	matches := []Match{}
	if err := r.db.SelectContext(ctx, &matches, selectMatch+` WHERE m.deleted_at IS NULL ORDER BY m.match_date DESC, m.match_time DESC, m.id DESC`); err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *repository) Update(ctx context.Context, id int64, req UpdateRequest) (*Match, error) {
	const q = `
		UPDATE matches
		SET match_date = $2::date, match_time = $3::time, home_team_id = $4, away_team_id = $5, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, q, id, req.MatchDate, req.MatchTime, req.HomeTeamID, req.AwayTeamID)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *repository) SoftDelete(ctx context.Context, id int64) error {
	const q = `UPDATE matches SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *repository) SaveResult(ctx context.Context, matchID int64, homeScore, awayScore int, goals []GoalInput) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE goals SET deleted_at = now(), updated_at = now() WHERE match_id = $1 AND deleted_at IS NULL`, matchID); err != nil {
		return err
	}

	const insertGoal = `INSERT INTO goals (match_id, player_id, team_id, minute) VALUES ($1, $2, $3, $4)`
	for _, g := range goals {
		if _, err := tx.ExecContext(ctx, insertGoal, matchID, g.PlayerID, g.TeamID, g.Minute); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE matches SET home_score = $2, away_score = $3, status = 'completed', updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, matchID, homeScore, awayScore); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *repository) Goals(ctx context.Context, matchID int64) ([]Goal, error) {
	const q = `
		SELECT g.id, g.match_id, g.player_id, p.name AS player_name, g.team_id, g.minute
		FROM goals g
		JOIN players p ON p.id = g.player_id
		WHERE g.match_id = $1 AND g.deleted_at IS NULL
		ORDER BY g.minute ASC, g.id ASC`
	goals := []Goal{}
	if err := r.db.SelectContext(ctx, &goals, q, matchID); err != nil {
		return nil, err
	}
	return goals, nil
}

func (r *repository) TopScorer(ctx context.Context, matchID int64) (*TopScorer, error) {
	const q = `
		SELECT g.player_id, p.name AS player_name, COUNT(*) AS goals
		FROM goals g
		JOIN players p ON p.id = g.player_id
		WHERE g.match_id = $1 AND g.deleted_at IS NULL
		GROUP BY g.player_id, p.name
		ORDER BY goals DESC, g.player_id ASC
		LIMIT 1`
	var ts TopScorer
	if err := r.db.GetContext(ctx, &ts, q, matchID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &ts, nil
}

func (r *repository) CumulativeWins(ctx context.Context, matchID, teamID int64) (int, error) {
	const q = `
		WITH target AS (
			SELECT match_date, match_time, id FROM matches WHERE id = $1
		)
		SELECT COUNT(*)
		FROM matches m, target t
		WHERE m.deleted_at IS NULL
			AND m.status = 'completed'
			AND (m.match_date, m.match_time, m.id) <= (t.match_date, t.match_time, t.id)
			AND (
				(m.home_team_id = $2 AND m.home_score > m.away_score)
				OR (m.away_team_id = $2 AND m.away_score > m.home_score)
			)`
	var count int
	if err := r.db.GetContext(ctx, &count, q, matchID, teamID); err != nil {
		return 0, err
	}
	return count, nil
}
