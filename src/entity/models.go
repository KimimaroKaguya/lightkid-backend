package entity

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
	Children []Child
	Trackers []Tracker
}

type Child struct {
	gorm.Model
	UserID      uint
	Name        string `gorm:"not null"`
	Nickname    string
	BirthDate   time.Time `gorm:"not null"`
	Gender      string    `gorm:"size:1"` // M, F, or empty
	ThemeColor  string
	BirthWeight float64
	BirthHeight float64
	Notes       string
	Logs        []Log
}

type Tracker struct {
	gorm.Model
	UserID      uint
	Name        string `gorm:"not null"`
	Icon        string
	Color       string
	Category    string // feed, sleep, poop, play, custom
	DefaultUnit string
}

type Log struct {
	gorm.Model
	ChildID   uint
	TrackerID uint
	LoggedAt  time.Time `gorm:"not null"`
	Value     float64
	Unit      string
	BaseValue float64
	Notes     string
}

type Milestone struct {
	gorm.Model
	Category    string
	Description string
	AgeRange    string
}

type UserMilestone struct {
	gorm.Model
	ChildID     uint
	MilestoneID uint
	AchievedAt  time.Time
	Notes       string
}

type GrowthStandard struct {
	gorm.Model
	Gender    string `gorm:"size:1;index"` // M, F
	AgeMonth  int    `gorm:"index"`
	WeightP3  float64
	WeightP50 float64
	WeightP97 float64
	HeightP3  float64
	HeightP50 float64
	HeightP97 float64
}
