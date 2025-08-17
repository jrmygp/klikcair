package userService

import (
	"klikcair/models"
	"klikcair/requests"
)

type UserService interface {
	FindAll() ([]models.User, error)
	FindByID(ID string) (models.User, error)
	Create(user requests.UserRequest) (models.User, error)
	DepositBalance(transaction requests.BalanceRequest) (models.Transaction, error)
	DeductBalance(transaction requests.BalanceRequest) (models.Transaction, error)
}
