package transactionService

import "klikcair/models"

type TransactionService interface {
	FindByUserID(UserID string) ([]models.Transaction, error)
}
