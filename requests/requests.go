package requests

type UserRequest struct {
	Balance  float64 `json:"balance" binding:"required"`
	Username string  `json:"username" binding:"required"`
}

type BalanceRequest struct {
	Amount float64 `json:"amount" binding:"required"`
	UserID string  `json:"userId" binding:"required"`
}
