package team

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/xyzcorp/football-backend/internal/apperr"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) Create(ctx context.Context, req CreateRequest) (*Team, error) {
	args := m.Called(ctx, req)
	if t, ok := args.Get(0).(*Team); ok {
		return t, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (*Team, error) {
	args := m.Called(ctx, id)
	if t, ok := args.Get(0).(*Team); ok {
		return t, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) List(ctx context.Context) ([]Team, error) {
	args := m.Called(ctx)
	return args.Get(0).([]Team), args.Error(1)
}

func (m *mockRepository) Update(ctx context.Context, id int64, req UpdateRequest) (*Team, error) {
	args := m.Called(ctx, id, req)
	if t, ok := args.Get(0).(*Team); ok {
		return t, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) UpdateLogo(ctx context.Context, id int64, logoURL string) (*Team, error) {
	args := m.Called(ctx, id, logoURL)
	if t, ok := args.Get(0).(*Team); ok {
		return t, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) SoftDelete(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

func sampleCreate() CreateRequest {
	return CreateRequest{
		Name:                "Garuda FC",
		FoundedYear:         1990,
		HeadquartersAddress: "Jl. Merdeka No. 1",
		City:                "Jakarta",
	}
}

func TestCreate_Success(t *testing.T) {
	repo := new(mockRepository)
	req := sampleCreate()
	repo.On("Create", mock.Anything, req).Return(&Team{ID: 1, Name: req.Name}, nil)

	svc := NewService(repo)
	team, err := svc.Create(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, int64(1), team.ID)
}

func TestGet_NotFound(t *testing.T) {
	repo := new(mockRepository)
	repo.On("GetByID", mock.Anything, int64(99)).Return(nil, ErrNotFound)

	svc := NewService(repo)
	_, err := svc.GetByID(context.Background(), 99)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 404, appErr.Status)
}

func TestDelete_NotFound(t *testing.T) {
	repo := new(mockRepository)
	repo.On("SoftDelete", mock.Anything, int64(5)).Return(ErrNotFound)

	svc := NewService(repo)
	err := svc.Delete(context.Background(), 5)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 404, appErr.Status)
}
