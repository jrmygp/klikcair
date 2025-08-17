package userRepository

import "klikcair/models"

type UserRepository interface {
	FindAll() ([]models.User, error)
	FindByID(ID string) (models.User, error)
	Create(user models.User) (models.User, error)
	DepositBalance(user models.User, transaction models.Transaction) (models.Transaction, error)
	DeductBalance(user models.User, transaction models.Transaction) (models.Transaction, error)
}
