package models

import "time"

// BaseModel contains fields shared by all database models.
//
// We define it ourselves instead of using gorm.Model because gorm.Model adds
// DeletedAt for soft deletes. The initial database schema does not include
// soft delete behavior, so keeping the base model explicit makes the schema
// easier to understand and control.
type BaseModel struct {
	ID        uint64    `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}
