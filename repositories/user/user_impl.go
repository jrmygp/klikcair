package userRepository

import (
	"errors"
	"klikcair/models"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *repository {
	return &repository{db}
}

func (r *repository) FindAll() ([]models.User, error) {
	var users []models.User

	err := r.db.Find(&users).Error

	return users, err
}

func (r *repository) FindByID(ID string) (models.User, error) {
	var user models.User

	err := r.db.First(&user, "id = ?", ID).Error

	return user, err
}

func (r *repository) Create(user models.User) (models.User, error) {
	var existingUser models.User

	err := r.db.Where("username = ?", user.Username).First(&existingUser).Error
	if err == nil {
		return models.User{}, errors.New("username already taken")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, err
	}

	err = r.db.Create(&user).Error
	return user, err
}

func (r *repository) DepositBalance(user models.User, transaction models.Transaction) (models.Transaction, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		if err := tx.Create(&transaction).Error; err != nil {
			return err
		}

		if err := tx.Preload("User").First(&transaction, "id = ?", transaction.ID).Error; err != nil {
			return err
		}

		return nil
	})

	return transaction, err
}

func (r *repository) DeductBalance(user models.User, transaction models.Transaction) (models.Transaction, error) {
	// Wrap in a transaction to keep atomicity
	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Update user
		if err := tx.Save(&user).Error; err != nil {
			return err
		}

		// Create transaction
		if err := tx.Create(&transaction).Error; err != nil {
			return err
		}

		// Reload transaction with preloaded User
		if err := tx.Preload("User").First(&transaction, "id = ?", transaction.ID).Error; err != nil {
			return err
		}

		return nil
	})

	return transaction, err
}
