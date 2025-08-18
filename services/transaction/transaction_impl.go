package transactionService

import (
	"errors"
	"klikcair/models"
	transactionRepository "klikcair/repositories/transaction"

	"gorm.io/gorm"
)

type service struct {
	repository transactionRepository.TransactionRepository
}

func NewService(repository transactionRepository.TransactionRepository) *service {
	return &service{repository}
}

func (s *service) FindByUserID(UserID string) ([]models.Transaction, error) {
	transactions, err := s.repository.FindByUserID(UserID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return []models.Transaction{}, nil
	}

	return transactions, err
}
