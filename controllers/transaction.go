package controller

import (
	"klikcair/responses"
	transactionService "klikcair/services/transaction"
	userService "klikcair/services/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	transactionService transactionService.TransactionService
	userService        userService.UserService
}

func NewTransactionController(ts transactionService.TransactionService, us userService.UserService) *TransactionController {
	return &TransactionController{ts, us}
}

func (h *TransactionController) FindByUserID(c *gin.Context) {
	userId := c.Param("id")

	transactions, err := h.transactionService.FindByUserID(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	var lastFiveTransactions []responses.SimpleTransactionResponse
	for _, item := range transactions {
		lastFiveTransactions = append(lastFiveTransactions, responses.SimpleTransactionResponse{
			Amount:    item.Amount,
			Type:      item.Type,
			CreatedAt: item.CreatedAt,
		})
	}

	user, err := h.userService.FindByID(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	var inquiryResponse = responses.BalanceInquiryReponse{
		UserID:               user.ID,
		Username:             user.Username,
		UserBalance:          user.Balance,
		LastFiveTransactions: lastFiveTransactions,
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "Success",
		Data:   inquiryResponse,
	}

	c.JSON(http.StatusOK, webResponse)
}
