package match

import "time"

const (
	StatusScheduled = "scheduled"
	StatusCompleted = "completed"
)

type Match struct {
	ID           int64     `db:"id" json:"id"`
	MatchDate    string    `db:"match_date" json:"match_date"`
	MatchTime    string    `db:"match_time" json:"match_time"`
	HomeTeamID   int64     `db:"home_team_id" json:"home_team_id"`
	AwayTeamID   int64     `db:"away_team_id" json:"away_team_id"`
	HomeTeamName string    `db:"home_team_name" json:"home_team_name"`
	AwayTeamName string    `db:"away_team_name" json:"away_team_name"`
	Status       string    `db:"status" json:"status"`
	HomeScore    int        `db:"home_score" json:"home_score"`
	AwayScore    int        `db:"away_score" json:"away_score"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type Goal struct {
	ID         int64  `db:"id" json:"id"`
	MatchID    int64  `db:"match_id" json:"match_id"`
	PlayerID   int64  `db:"player_id" json:"player_id"`
	PlayerName string `db:"player_name" json:"player_name"`
	TeamID     int64  `db:"team_id" json:"team_id"`
	Minute     int    `db:"minute" json:"minute"`
}

type CreateRequest struct {
	MatchDate  string `json:"match_date" binding:"required,datetime=2006-01-02"`
	MatchTime  string `json:"match_time" binding:"required,datetime=15:04"`
	HomeTeamID int64  `json:"home_team_id" binding:"required"`
	AwayTeamID int64  `json:"away_team_id" binding:"required,nefield=HomeTeamID"`
}

type UpdateRequest struct {
	MatchDate  string `json:"match_date" binding:"required,datetime=2006-01-02"`
	MatchTime  string `json:"match_time" binding:"required,datetime=15:04"`
	HomeTeamID int64  `json:"home_team_id" binding:"required"`
	AwayTeamID int64  `json:"away_team_id" binding:"required,nefield=HomeTeamID"`
}

type GoalInput struct {
	PlayerID int64 `json:"player_id" binding:"required"`
	TeamID   int64 `json:"team_id" binding:"required"`
	Minute   int   `json:"minute" binding:"required,gte=1,lte=130"`
}

type ReportResultRequest struct {
	Goals []GoalInput `json:"goals" binding:"omitempty,dive"`
}

type TeamScore struct {
	TeamID int64  `json:"team_id"`
	Name   string `json:"name"`
	Score  int    `json:"score"`
}

type TopScorer struct {
	PlayerID   int64  `db:"player_id" json:"player_id"`
	PlayerName string `db:"player_name" json:"player_name"`
	Goals      int    `db:"goals" json:"goals"`
}

type Report struct {
	MatchID           int64      `json:"match_id"`
	MatchDate         string     `json:"match_date"`
	MatchTime         string     `json:"match_time"`
	HomeTeam          TeamScore  `json:"home_team"`
	AwayTeam          TeamScore  `json:"away_team"`
	FinalScore        string     `json:"final_score"`
	Status            string     `json:"status"`
	Result            string     `json:"result"`
	TopScorer         *TopScorer `json:"top_scorer"`
	HomeTeamTotalWins int        `json:"home_team_total_wins"`
	AwayTeamTotalWins int        `json:"away_team_total_wins"`
	Goals             []Goal     `json:"goals"`
}
