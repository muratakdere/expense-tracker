package models

import "time"

type RefreshToken struct {
	BaseModel

	UserID uint64 `gorm:"not null;index"`
	User   User   `gorm:"constraint:OnDelete:CASCADE;"`

	TokenHash         string     `gorm:"type:char(64);not null;uniqueIndex"`
	ExpiresAt         time.Time  `gorm:"not null;index"`
	RevokedAt         *time.Time `gorm:"index"`
	ReplacedByTokenID *uint64
}
