package match

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/xyzcorp/football-backend/internal/apperr"
	"github.com/xyzcorp/football-backend/internal/player"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) Create(ctx context.Context, req CreateRequest) (*Match, error) {
	args := m.Called(ctx, req)
	return getMatch(args), args.Error(1)
}

func (m *mockRepository) GetByID(ctx context.Context, id int64) (*Match, error) {
	args := m.Called(ctx, id)
	return getMatch(args), args.Error(1)
}

func (m *mockRepository) List(ctx context.Context) ([]Match, error) {
	args := m.Called(ctx)
	return args.Get(0).([]Match), args.Error(1)
}

func (m *mockRepository) Update(ctx context.Context, id int64, req UpdateRequest) (*Match, error) {
	args := m.Called(ctx, id, req)
	return getMatch(args), args.Error(1)
}

func (m *mockRepository) SoftDelete(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRepository) SaveResult(ctx context.Context, matchID int64, homeScore, awayScore int, goals []GoalInput) error {
	return m.Called(ctx, matchID, homeScore, awayScore, goals).Error(0)
}

func (m *mockRepository) Goals(ctx context.Context, matchID int64) ([]Goal, error) {
	args := m.Called(ctx, matchID)
	return args.Get(0).([]Goal), args.Error(1)
}

func (m *mockRepository) TopScorer(ctx context.Context, matchID int64) (*TopScorer, error) {
	args := m.Called(ctx, matchID)
	if ts, ok := args.Get(0).(*TopScorer); ok {
		return ts, args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) CumulativeWins(ctx context.Context, matchID, teamID int64) (int, error) {
	args := m.Called(ctx, matchID, teamID)
	return args.Int(0), args.Error(1)
}

func getMatch(args mock.Arguments) *Match {
	if mt, ok := args.Get(0).(*Match); ok {
		return mt
	}
	return nil
}

type mockTeamChecker struct {
	mock.Mock
}

func (m *mockTeamChecker) ExistsByID(ctx context.Context, id int64) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

type mockPlayerLookup struct {
	mock.Mock
}

func (m *mockPlayerLookup) TeamID(ctx context.Context, playerID int64) (int64, error) {
	args := m.Called(ctx, playerID)
	return args.Get(0).(int64), args.Error(1)
}

func TestResultStatus(t *testing.T) {
	assert.Equal(t, "Tim Home Menang", ResultStatus(3, 1))
	assert.Equal(t, "Tim Away Menang", ResultStatus(0, 2))
	assert.Equal(t, "Draw", ResultStatus(1, 1))
}

func TestReportResult_Success(t *testing.T) {
	repo := new(mockRepository)
	players := new(mockPlayerLookup)

	scheduled := &Match{ID: 1, HomeTeamID: 10, AwayTeamID: 20, Status: StatusScheduled}
	completed := &Match{ID: 1, HomeTeamID: 10, AwayTeamID: 20, Status: StatusCompleted, HomeScore: 2, AwayScore: 1}

	repo.On("GetByID", mock.Anything, int64(1)).Return(scheduled, nil).Once()
	players.On("TeamID", mock.Anything, int64(100)).Return(int64(10), nil)
	players.On("TeamID", mock.Anything, int64(101)).Return(int64(10), nil)
	players.On("TeamID", mock.Anything, int64(200)).Return(int64(20), nil)
	repo.On("SaveResult", mock.Anything, int64(1), 2, 1, mock.Anything).Return(nil)
	repo.On("GetByID", mock.Anything, int64(1)).Return(completed, nil).Once()

	svc := NewService(repo, new(mockTeamChecker), players)
	req := ReportResultRequest{Goals: []GoalInput{
		{PlayerID: 100, TeamID: 10, Minute: 12},
		{PlayerID: 101, TeamID: 10, Minute: 40},
		{PlayerID: 200, TeamID: 20, Minute: 77},
	}}

	m, err := svc.ReportResult(context.Background(), 1, req)
	require.NoError(t, err)
	assert.Equal(t, 2, m.HomeScore)
	assert.Equal(t, 1, m.AwayScore)
	repo.AssertExpectations(t)
}

func TestReportResult_AlreadyCompleted(t *testing.T) {
	repo := new(mockRepository)
	repo.On("GetByID", mock.Anything, int64(1)).Return(&Match{ID: 1, Status: StatusCompleted}, nil)

	svc := NewService(repo, new(mockTeamChecker), new(mockPlayerLookup))
	_, err := svc.ReportResult(context.Background(), 1, ReportResultRequest{})

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 409, appErr.Status)
}

func TestReportResult_GoalTeamNotInMatch(t *testing.T) {
	repo := new(mockRepository)
	repo.On("GetByID", mock.Anything, int64(1)).Return(&Match{ID: 1, HomeTeamID: 10, AwayTeamID: 20, Status: StatusScheduled}, nil)

	svc := NewService(repo, new(mockTeamChecker), new(mockPlayerLookup))
	req := ReportResultRequest{Goals: []GoalInput{{PlayerID: 1, TeamID: 99, Minute: 10}}}
	_, err := svc.ReportResult(context.Background(), 1, req)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 400, appErr.Status)
}

func TestReportResult_PlayerWrongTeam(t *testing.T) {
	repo := new(mockRepository)
	players := new(mockPlayerLookup)
	repo.On("GetByID", mock.Anything, int64(1)).Return(&Match{ID: 1, HomeTeamID: 10, AwayTeamID: 20, Status: StatusScheduled}, nil)
	players.On("TeamID", mock.Anything, int64(100)).Return(int64(20), nil)

	svc := NewService(repo, new(mockTeamChecker), players)
	req := ReportResultRequest{Goals: []GoalInput{{PlayerID: 100, TeamID: 10, Minute: 10}}}
	_, err := svc.ReportResult(context.Background(), 1, req)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 400, appErr.Status)
}

func TestReportResult_PlayerNotFound(t *testing.T) {
	repo := new(mockRepository)
	players := new(mockPlayerLookup)
	repo.On("GetByID", mock.Anything, int64(1)).Return(&Match{ID: 1, HomeTeamID: 10, AwayTeamID: 20, Status: StatusScheduled}, nil)
	players.On("TeamID", mock.Anything, int64(100)).Return(int64(0), player.ErrNotFound)

	svc := NewService(repo, new(mockTeamChecker), players)
	req := ReportResultRequest{Goals: []GoalInput{{PlayerID: 100, TeamID: 10, Minute: 10}}}
	_, err := svc.ReportResult(context.Background(), 1, req)

	appErr, ok := apperr.From(err)
	require.True(t, ok)
	assert.Equal(t, 400, appErr.Status)
}

func TestReport_Assembly(t *testing.T) {
	repo := new(mockRepository)
	completed := &Match{
		ID: 1, MatchDate: "2026-06-01", MatchTime: "19:30",
		HomeTeamID: 10, AwayTeamID: 20,
		HomeTeamName: "Garuda FC", AwayTeamName: "Rajawali FC",
		Status: StatusCompleted, HomeScore: 3, AwayScore: 1,
	}
	repo.On("GetByID", mock.Anything, int64(1)).Return(completed, nil)
	repo.On("Goals", mock.Anything, int64(1)).Return([]Goal{{ID: 1, PlayerID: 100, PlayerName: "Budi", TeamID: 10, Minute: 10}}, nil)
	repo.On("TopScorer", mock.Anything, int64(1)).Return(&TopScorer{PlayerID: 100, PlayerName: "Budi", Goals: 2}, nil)
	repo.On("CumulativeWins", mock.Anything, int64(1), int64(10)).Return(5, nil)
	repo.On("CumulativeWins", mock.Anything, int64(1), int64(20)).Return(2, nil)

	svc := NewService(repo, new(mockTeamChecker), new(mockPlayerLookup))
	report, err := svc.Report(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, "3 - 1", report.FinalScore)
	assert.Equal(t, "Tim Home Menang", report.Result)
	assert.Equal(t, 5, report.HomeTeamTotalWins)
	assert.Equal(t, 2, report.AwayTeamTotalWins)
	require.NotNil(t, report.TopScorer)
	assert.Equal(t, "Budi", report.TopScorer.PlayerName)
}
