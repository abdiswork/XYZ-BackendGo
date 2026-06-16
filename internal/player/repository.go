package player

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("player not found")

type Repository interface {
	Create(ctx context.Context, req CreateRequest) (*Player, error)
	GetByID(ctx context.Context, id int64) (*Player, error)
	List(ctx context.Context, teamID *int64) ([]Player, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Player, error)
	SoftDelete(ctx context.Context, id int64) error
	TeamID(ctx context.Context, id int64) (int64, error)
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, req CreateRequest) (*Player, error) {
	const q = `
		INSERT INTO players (team_id, name, height_cm, weight_kg, position, jersey_number)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at`
	var p Player
	if err := r.db.GetContext(ctx, &p, q, req.TeamID, req.Name, req.HeightCm, req.WeightKg, req.Position, req.JerseyNumber); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetByID(ctx context.Context, id int64) (*Player, error) {
	const q = `
		SELECT id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at
		FROM players
		WHERE id = $1 AND deleted_at IS NULL`
	var p Player
	if err := r.db.GetContext(ctx, &p, q, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) List(ctx context.Context, teamID *int64) ([]Player, error) {
	const base = `
		SELECT id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at
		FROM players
		WHERE deleted_at IS NULL`
	players := []Player{}
	if teamID != nil {
		if err := r.db.SelectContext(ctx, &players, base+` AND team_id = $1 ORDER BY jersey_number ASC`, *teamID); err != nil {
			return nil, err
		}
		return players, nil
	}
	if err := r.db.SelectContext(ctx, &players, base+` ORDER BY team_id ASC, jersey_number ASC`); err != nil {
		return nil, err
	}
	return players, nil
}

func (r *repository) Update(ctx context.Context, id int64, req UpdateRequest) (*Player, error) {
	const q = `
		UPDATE players
		SET team_id = $2, name = $3, height_cm = $4, weight_kg = $5, position = $6, jersey_number = $7, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at`
	var p Player
	if err := r.db.GetContext(ctx, &p, q, id, req.TeamID, req.Name, req.HeightCm, req.WeightKg, req.Position, req.JerseyNumber); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) SoftDelete(ctx context.Context, id int64) error {
	const q = `UPDATE players SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`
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

func (r *repository) TeamID(ctx context.Context, id int64) (int64, error) {
	const q = `SELECT team_id FROM players WHERE id = $1 AND deleted_at IS NULL`
	var teamID int64
	if err := r.db.GetContext(ctx, &teamID, q, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrNotFound
		}
		return 0, err
	}
	return teamID, nil
}
