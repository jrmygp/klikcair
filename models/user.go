package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	ID       string `gorm:"type:varchar(191);primaryKey"`
	Balance  float64
	Username string
}
