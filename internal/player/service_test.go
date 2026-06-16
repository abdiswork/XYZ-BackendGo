package player

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/xyzcorp/football-backend/internal/apperr"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) Create(ctx context.Context, req CreateRequest) (*Player, error) {
	args := m.Called(ctx, req)
	if p, ok := args.Get(0).(*Player); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (*Player, error) {
	args := m.Called(ctx, id)
	if p, ok := args.Get(0).(*Player); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) List(ctx context.Context, teamID *int64) ([]Player, error) {
	args := m.Called(ctx, teamID)
	return args.Get(0).([]Player), args.Error(1)
}

func (m *mockRepository) Update(ctx context.Context, id int64, req UpdateRequest) (*Player, error) {
	args := m.Called(ctx, id, req)
	if p, ok := args.Get(0).(*Player); ok {
		return p, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) SoftDelete(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRepository) TeamID(ctx context.Context, id int64) (int64, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(int64), args.Error(1)
}

type mockTeamChecker struct {
	mock.Mock
}

func (m *mockTeamChecker) ExistsByID(ctx context.Context, id int64) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

func sampleCreate() CreateRequest {
	return CreateRequest{
		TeamID:       1,
		Name:         "Budi",
		HeightCm:     180,
		WeightKg:     75,
		Position:     PositionForward,
		JerseyNumber: 10,
	}
}

func TestCreate_Success(t *testing.T) {
	repo := new(mockRepository)
	teams := new(mockTeamChecker)
	req := sampleCreate()

	teams.On("ExistsByID", mock.Anything, int64(1)).Return(true, nil)
	repo.On("Create", mock.Anything, req).Return(&Player{ID: 1, TeamID: 1, JerseyNumber: 10}, nil)

	svc := NewService(repo, teams)
	p, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, int64(1), p.ID)
}

func TestCreate_TeamMissing(t *testing.T) {
	repo := new(mockRepository)
	teams := new(mockTeamChecker)

	teams.On("ExistsByID", mock.Anything, int64(1)).Return(false, nil)

	svc := NewService(repo, teams)
	_, err := svc.Create(context.Background(), sampleCreate())

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 400, appErr.Status)
}

func TestCreate_JerseyConflict(t *testing.T) {
	repo := new(mockRepository)
	teams := new(mockTeamChecker)
	req := sampleCreate()

	teams.On("ExistsByID", mock.Anything, int64(1)).Return(true, nil)
	repo.On("Create", mock.Anything, req).Return(nil, &pgconn.PgError{Code: "23505"})

	svc := NewService(repo, teams)
	_, err := svc.Create(context.Background(), req)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 409, appErr.Status)
}
