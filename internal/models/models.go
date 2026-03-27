package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Admin struct {
	ID           uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (a *Admin) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

type Team struct {
	ID           uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	Name         string    `gorm:"not null" json:"name"`
	LogoURL      string    `json:"logo_url"`
	FoundedYear  int       `gorm:"not null" json:"founded_year"`
	Address      string    `gorm:"not null" json:"address"`
	City         string    `gorm:"not null" json:"city"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (t *Team) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

// PlayerPosition sesuai studi kasus
type PlayerPosition string

const (
	PositionForward  PlayerPosition = "penyerang"
	PositionMid      PlayerPosition = "gelandang"
	PositionDefender PlayerPosition = "bertahan"
	PositionKeeper PlayerPosition = "penjaga_gawang"
)

type Player struct {
	ID           uuid.UUID      `gorm:"type:text;primaryKey" json:"id"`
	TeamID       uuid.UUID      `gorm:"type:text;not null;index" json:"team_id"`
	Team         Team           `json:"team,omitempty"`
	Name         string         `gorm:"not null" json:"name"`
	HeightCM     int            `gorm:"not null" json:"height_cm"`
	WeightKG     int            `gorm:"not null" json:"weight_kg"`
	Position     PlayerPosition `gorm:"type:text;not null" json:"position"`
	JerseyNumber int            `gorm:"not null" json:"jersey_number"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (p *Player) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type Match struct {
	ID          uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	HomeTeamID  uuid.UUID `gorm:"type:text;not null;index" json:"home_team_id"`
	AwayTeamID  uuid.UUID `gorm:"type:text;not null;index" json:"away_team_id"`
	HomeTeam    Team      `json:"home_team,omitempty"`
	AwayTeam    Team      `json:"away_team,omitempty"`
	MatchDate   time.Time `gorm:"not null" json:"match_date"`
	MatchTime   string    `gorm:"not null" json:"match_time"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Result      *MatchResult `gorm:"foreignKey:MatchID" json:"result,omitempty"`
}

func (m *Match) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

type MatchResult struct {
	ID         uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	MatchID    uuid.UUID `gorm:"type:text;uniqueIndex;not null" json:"match_id"`
	Match      Match     `json:"-"`
	HomeScore  int       `gorm:"not null" json:"home_score"`
	AwayScore  int       `gorm:"not null" json:"away_score"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	Goals      []Goal    `json:"goals,omitempty"`
}

func (r *MatchResult) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

type Goal struct {
	ID             uuid.UUID `gorm:"type:text;primaryKey" json:"id"`
	MatchResultID  uuid.UUID `gorm:"type:text;not null;index" json:"match_result_id"`
	PlayerID       uuid.UUID `gorm:"type:text;not null;index" json:"player_id"`
	Player         Player    `json:"player,omitempty"`
	OccurredMinute int       `gorm:"not null" json:"occurred_minute"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (g *Goal) BeforeCreate(tx *gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}
