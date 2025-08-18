package transactionRepository

import "klikcair/models"

type TransactionRepository interface {
	FindByUserID(UserID string) ([]models.Transaction, error)
}
