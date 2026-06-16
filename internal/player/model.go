package player

import "time"

const (
	PositionForward    = "penyerang"
	PositionMidfielder = "gelandang"
	PositionDefender   = "bertahan"
	PositionGoalkeeper = "penjaga_gawang"
)

type Player struct {
	ID           int64      `db:"id" json:"id"`
	TeamID       int64      `db:"team_id" json:"team_id"`
	Name         string     `db:"name" json:"name"`
	HeightCm     int        `db:"height_cm" json:"height_cm"`
	WeightKg     int        `db:"weight_kg" json:"weight_kg"`
	Position     string     `db:"position" json:"position"`
	JerseyNumber int        `db:"jersey_number" json:"jersey_number"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at" json:"-"`
}

type CreateRequest struct {
	TeamID       int64  `json:"team_id" binding:"required"`
	Name         string `json:"name" binding:"required,min=2,max=100"`
	HeightCm     int    `json:"height_cm" binding:"required,gte=100,lte=250"`
	WeightKg     int    `json:"weight_kg" binding:"required,gte=30,lte=200"`
	Position     string `json:"position" binding:"required,oneof=penyerang gelandang bertahan penjaga_gawang"`
	JerseyNumber int    `json:"jersey_number" binding:"required,gte=1,lte=99"`
}

type UpdateRequest struct {
	TeamID       int64  `json:"team_id" binding:"required"`
	Name         string `json:"name" binding:"required,min=2,max=100"`
	HeightCm     int    `json:"height_cm" binding:"required,gte=100,lte=250"`
	WeightKg     int    `json:"weight_kg" binding:"required,gte=30,lte=200"`
	Position     string `json:"position" binding:"required,oneof=penyerang gelandang bertahan penjaga_gawang"`
	JerseyNumber int    `json:"jersey_number" binding:"required,gte=1,lte=99"`
}
