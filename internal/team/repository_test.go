package team

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMockDB(t *testing.T) (*sqlx.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	return sqlx.NewDb(db, "postgres"), mock
}

func TestRepositoryCreate(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.Close()

	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "name", "logo_url", "founded_year", "headquarters_address", "city", "created_at", "updated_at", "deleted_at",
	}).AddRow(int64(1), "Garuda FC", nil, 1990, "Jl. Merdeka No. 1", "Jakarta", now, now, nil)

	mock.ExpectQuery("INSERT INTO teams").
		WithArgs("Garuda FC", nil, 1990, "Jl. Merdeka No. 1", "Jakarta").
		WillReturnRows(rows)

	repo := NewRepository(db)
	team, err := repo.Create(context.Background(), CreateRequest{
		Name:                "Garuda FC",
		FoundedYear:         1990,
		HeadquartersAddress: "Jl. Merdeka No. 1",
		City:                "Jakarta",
	})

	require.NoError(t, err)
	assert.Equal(t, int64(1), team.ID)
	assert.Equal(t, "Garuda FC", team.Name)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRepositorySoftDelete_NotFound(t *testing.T) {
	db, mock := newMockDB(t)
	defer db.Close()

	mock.ExpectExec("UPDATE teams SET deleted_at").
		WithArgs(int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	repo := NewRepository(db)
	err := repo.SoftDelete(context.Background(), 42)

	assert.ErrorIs(t, err, ErrNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}
