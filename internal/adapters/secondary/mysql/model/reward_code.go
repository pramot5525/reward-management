package model

import (
	"time"

	"gorm.io/gorm"
)

type RewardCode struct {
	gorm.Model
	RewardID    uint `gorm:"index"`
	Code        string
	IsAvailable bool
	ExpiredDate *time.Time
	CreatedBy   string
	UpdatedBy   string
}

type RewardTransaction struct {
	gorm.Model
	RewardCodeID uint `gorm:"index"`
	UserID       string
	Status       string
	ErrorMsg     string
}

type Tier struct {
	gorm.Model
	RewardID uint `gorm:"index"`
	TierID   string
}

type RewardUser struct {
	gorm.Model
	RewardID uint `gorm:"index"`
	UserID   string
}

type LoyaltyTier struct {
	gorm.Model
	Code     string `gorm:"size:50"`
	Name     string `gorm:"size:100"`
	ImageURL string `gorm:"size:500"`
}
