package models

import "time"

type Transaction struct {
	ID        string `gorm:"type:varchar(191);primaryKey"`
	UserID    string `gorm:"type:varchar(191);index"`
	User      User   `gorm:"foreignKey:UserID;references:ID"`
	Type      string
	Amount    float64
	CreatedAt time.Time
	UpdatedAt time.Time
}
