package responses

import "time"

type UserResponse struct {
	ID       string  `json:"id"`
	Username string  `json:"username"`
	Balance  float64 `json:"balance"`
}

type TransactionResponse struct {
	UserID   string  `json:"userId"`
	Username string  `json:"username"`
	Amount   float64 `json:"amount"`
}

type SimpleTransactionResponse struct {
	Amount    float64   `json:"amount"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"createdAt"`
}

type BalanceInquiryReponse struct {
	UserID               string                      `json:"userId"`
	Username             string                      `json:"username"`
	UserBalance          float64                     `json:"userBalance"`
	LastFiveTransactions []SimpleTransactionResponse `json:"lastTransactions"`
}
