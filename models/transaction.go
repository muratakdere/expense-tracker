package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transaction struct {
	BaseModel

	UserID      uint64          `gorm:"not null;index:idx_transactions_user_date,priority:1;index:idx_transactions_user_category,priority:1;index:idx_transactions_user_type,priority:1"`
	CategoryID  uint64          `gorm:"not null;index:idx_transactions_user_category,priority:2"`
	Amount      decimal.Decimal `gorm:"type:numeric(14,2);not null"`
	Description string          `gorm:"type:varchar(255)"`
	Date        time.Time       `gorm:"not null;index:idx_transactions_user_date,priority:2"`
	Type        TransactionType `gorm:"type:varchar(10);not null;index:idx_transactions_user_type,priority:2;check:transactions_type_valid,type IN ('income','expense')"`

	User     User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Category Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}
