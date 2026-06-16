package team

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
)

var ErrNotFound = errors.New("team not found")

type Repository interface {
	Create(ctx context.Context, req CreateRequest) (*Team, error)
	GetByID(ctx context.Context, id int64) (*Team, error)
	List(ctx context.Context) ([]Team, error)
	Update(ctx context.Context, id int64, req UpdateRequest) (*Team, error)
	UpdateLogo(ctx context.Context, id int64, logoURL string) (*Team, error)
	SoftDelete(ctx context.Context, id int64) error
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, req CreateRequest) (*Team, error) {
	const q = `
		INSERT INTO teams (name, logo_url, founded_year, headquarters_address, city)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, logo_url, founded_year, headquarters_address, city, created_at, updated_at, deleted_at`
	var t Team
	if err := r.db.GetContext(ctx, &t, q, req.Name, req.LogoURL, req.FoundedYear, req.HeadquartersAddress, req.City); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repository) GetByID(ctx context.Context, id int64) (*Team, error) {
	const q = `
		SELECT id, name, logo_url, founded_year, headquarters_address, city, created_at, updated_at, deleted_at
		FROM teams
		WHERE id = $1 AND deleted_at IS NULL`
	var t Team
	if err := r.db.GetContext(ctx, &t, q, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *repository) List(ctx context.Context) ([]Team, error) {
	const q = `
		SELECT id, name, logo_url, founded_year, headquarters_address, city, created_at, updated_at, deleted_at
		FROM teams
		WHERE deleted_at IS NULL
		ORDER BY name ASC`
	teams := []Team{}
	if err := r.db.SelectContext(ctx, &teams, q); err != nil {
		return nil, err
	}
	return teams, nil
}

func (r *repository) Update(ctx context.Context, id int64, req UpdateRequest) (*Team, error) {
	const q = `
		UPDATE teams
		SET name = $2, logo_url = $3, founded_year = $4, headquarters_address = $5, city = $6, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, logo_url, founded_year, headquarters_address, city, created_at, updated_at, deleted_at`
	var t Team
	if err := r.db.GetContext(ctx, &t, q, id, req.Name, req.LogoURL, req.FoundedYear, req.HeadquartersAddress, req.City); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *repository) UpdateLogo(ctx context.Context, id int64, logoURL string) (*Team, error) {
	const q = `
		UPDATE teams
		SET logo_url = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, name, logo_url, founded_year, headquarters_address, city, created_at, updated_at, deleted_at`
	var t Team
	if err := r.db.GetContext(ctx, &t, q, id, logoURL); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *repository) SoftDelete(ctx context.Context, id int64) error {
	const q = `UPDATE teams SET deleted_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`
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

func (r *repository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1 AND deleted_at IS NULL)`
	var exists bool
	if err := r.db.GetContext(ctx, &exists, q, id); err != nil {
		return false, err
	}
	return exists, nil
}
