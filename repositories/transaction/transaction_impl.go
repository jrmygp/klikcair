package transactionRepository

import (
	"klikcair/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *repository {
	return &repository{db}
}

func (r *repository) FindByUserID(UserID string) ([]models.Transaction, error) {
	var transaction []models.Transaction

	err := r.db.Preload("User").
		Where("user_id = ?", UserID).
		Order("created_at desc").
		Limit(5).
		Find(&transaction).Error

	return transaction, err
}
