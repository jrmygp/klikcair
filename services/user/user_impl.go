package userService

import (
	"errors"
	"fmt"
	"klikcair/models"
	userRepository "klikcair/repositories/user"
	"klikcair/requests"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type service struct {
	repository userRepository.UserRepository
}

func NewService(repository userRepository.UserRepository) *service {
	return &service{repository}
}

func (s *service) FindAll() ([]models.User, error) {
	users, err := s.repository.FindAll()
	return users, err
}

func (s *service) FindByID(ID string) (models.User, error) {
	user, err := s.repository.FindByID(ID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, nil
	}

	return user, err
}

func (s *service) Create(userRequest requests.UserRequest) (models.User, error) {
	if userRequest.Balance < 0 {
		return models.User{}, fmt.Errorf("balance cannot be negative")
	}

	user := models.User{
		Username: userRequest.Username,
		ID:       uuid.NewString(),
		Balance:  userRequest.Balance,
	}

	newUser, err := s.repository.Create(user)
	return newUser, err
}

func (s *service) DepositBalance(transactionRequest requests.BalanceRequest) (models.Transaction, error) {
	if transactionRequest.Amount < 0 {
		return models.Transaction{}, fmt.Errorf("amount cannot be negative")
	}

	user, err := s.repository.FindByID(transactionRequest.UserID)
	if err != nil {
		return models.Transaction{}, err
	}

	if transactionRequest.Amount != 0 {
		user.Balance = user.Balance + transactionRequest.Amount
	}

	transaction := models.Transaction{
		ID:     uuid.NewString(),
		UserID: transactionRequest.UserID,
		Amount: transactionRequest.Amount,
		Type:   "deposit",
	}

	newTransaction, err := s.repository.DepositBalance(user, transaction)
	return newTransaction, err
}

func (s *service) DeductBalance(transactionRequest requests.BalanceRequest) (models.Transaction, error) {
	if transactionRequest.Amount < 0 {
		return models.Transaction{}, fmt.Errorf("amount cannot be negative")
	}
	user, err := s.repository.FindByID(transactionRequest.UserID)
	if err != nil {
		return models.Transaction{}, err
	}

	if transactionRequest.Amount != 0 {
		user.Balance = user.Balance - transactionRequest.Amount
	}

	transaction := models.Transaction{
		ID:     uuid.NewString(),
		UserID: transactionRequest.UserID,
		Amount: transactionRequest.Amount,
		Type:   "withdraw",
	}

	newTransaction, err := s.repository.DepositBalance(user, transaction)
	return newTransaction, err
}
