package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/xyzcorp/football-backend/internal/apperr"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) Create(ctx context.Context, username, passwordHash string) (*User, error) {
	args := m.Called(ctx, username, passwordHash)
	if u, ok := args.Get(0).(*User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	args := m.Called(ctx, username)
	if u, ok := args.Get(0).(*User); ok {
		return u, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func newTestService(repo Repository) Service {
	return NewService(repo, NewTokenManager("test-secret-test-secret", time.Hour), bcrypt.MinCost)
}

func TestRegister_Success(t *testing.T) {
	repo := new(mockRepository)
	repo.On("ExistsByUsername", mock.Anything, "admin").Return(false, nil)
	repo.On("Create", mock.Anything, "admin", mock.Anything).Return(&User{ID: 1, Username: "admin"}, nil)

	svc := newTestService(repo)
	res, err := svc.Register(context.Background(), RegisterRequest{Username: "admin", Password: "password123"})

	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
	assert.Equal(t, int64(1), res.User.ID)
	repo.AssertExpectations(t)
}

func TestRegister_Conflict(t *testing.T) {
	repo := new(mockRepository)
	repo.On("ExistsByUsername", mock.Anything, "admin").Return(true, nil)

	svc := newTestService(repo)
	_, err := svc.Register(context.Background(), RegisterRequest{Username: "admin", Password: "password123"})

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 409, appErr.Status)
}

func TestLogin_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	repo := new(mockRepository)
	repo.On("GetByUsername", mock.Anything, "admin").Return(&User{ID: 7, Username: "admin", PasswordHash: string(hash)}, nil)

	svc := newTestService(repo)
	res, err := svc.Login(context.Background(), LoginRequest{Username: "admin", Password: "password123"})

	require.NoError(t, err)
	assert.NotEmpty(t, res.Token)
	assert.Equal(t, int64(7), res.User.ID)
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	repo := new(mockRepository)
	repo.On("GetByUsername", mock.Anything, "admin").Return(&User{ID: 7, Username: "admin", PasswordHash: string(hash)}, nil)

	svc := newTestService(repo)
	_, err := svc.Login(context.Background(), LoginRequest{Username: "admin", Password: "wrong-password"})

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 401, appErr.Status)
}

func TestLogin_NotFound(t *testing.T) {
	repo := new(mockRepository)
	repo.On("GetByUsername", mock.Anything, "ghost").Return(nil, ErrNotFound)

	svc := newTestService(repo)
	_, err := svc.Login(context.Background(), LoginRequest{Username: "ghost", Password: "password123"})

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 401, appErr.Status)
	assert.False(t, errors.Is(err, ErrNotFound))
}
