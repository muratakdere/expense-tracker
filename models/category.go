package models

type Category struct {
	BaseModel

	UserID uint64          `gorm:"not null;index;uniqueIndex:idx_categories_user_name_type,priority:1"`
	Name   string          `gorm:"type:varchar(80);not null;uniqueIndex:idx_categories_user_name_type,priority:2"`
	Type   TransactionType `gorm:"type:varchar(10);not null;index;uniqueIndex:idx_categories_user_name_type,priority:3;check:categories_type_valid,type IN ('income','expense')"`

	User         User          `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Transactions []Transaction `gorm:"foreignKey:CategoryID"`
}
