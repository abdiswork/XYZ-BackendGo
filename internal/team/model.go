package team

import "time"

type Team struct {
	ID                  int64      `db:"id" json:"id"`
	Name                string     `db:"name" json:"name"`
	LogoURL             *string    `db:"logo_url" json:"logo_url"`
	FoundedYear         int        `db:"founded_year" json:"founded_year"`
	HeadquartersAddress string     `db:"headquarters_address" json:"headquarters_address"`
	City                string     `db:"city" json:"city"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt           *time.Time `db:"deleted_at" json:"-"`
}

type CreateRequest struct {
	Name                string  `json:"name" binding:"required,min=2,max=100"`
	LogoURL             *string `json:"logo_url" binding:"omitempty,url,max=500"`
	FoundedYear         int     `json:"founded_year" binding:"required,gte=1850,lte=2100"`
	HeadquartersAddress string  `json:"headquarters_address" binding:"required,min=3,max=255"`
	City                string  `json:"city" binding:"required,min=2,max=100"`
}

type UpdateRequest struct {
	Name                string  `json:"name" binding:"required,min=2,max=100"`
	LogoURL             *string `json:"logo_url" binding:"omitempty,url,max=500"`
	FoundedYear         int     `json:"founded_year" binding:"required,gte=1850,lte=2100"`
	HeadquartersAddress string  `json:"headquarters_address" binding:"required,min=3,max=255"`
	City                string  `json:"city" binding:"required,min=2,max=100"`
}
