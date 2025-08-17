package userController

import (
	"klikcair/models"
	"klikcair/requests"
	"klikcair/responses"
	userService "klikcair/services/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	service userService.UserService
}

func NewController(service userService.UserService) *UserController {
	return &UserController{service}
}

func convertUserResponse(o models.User) responses.UserResponse {
	return responses.UserResponse{
		ID:       o.ID,
		Username: o.Username,
		Balance:  o.Balance,
	}
}

func convertTransactionResponse(o models.Transaction) responses.TransactionResponse {
	return responses.TransactionResponse{
		UserID:   o.UserID,
		Username: o.User.Username,
		Amount:   o.Amount,
	}
}

func (h *UserController) FindAllUsers(c *gin.Context) {
	users, err := h.service.FindAll()
	if err != nil {
		webResponse := responses.Response{
			Code:   http.StatusBadRequest,
			Status: "ERROR",
			Data:   err.Error(),
		}

		c.JSON(http.StatusBadRequest, webResponse)
		return
	}

	var userResponses []responses.UserResponse

	if len(users) == 0 {
		webResponse := responses.Response{
			Code:   http.StatusOK,
			Status: "OK",
			Data:   []responses.UserResponse{},
		}
		c.JSON(http.StatusOK, webResponse)
		return
	}

	for _, user := range users {
		response := convertUserResponse(user)

		userResponses = append(userResponses, response)
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "Success",
		Data:   userResponses,
	}

	c.JSON(http.StatusOK, webResponse)
}

func (h *UserController) FindUserByID(c *gin.Context) {
	idParam := c.Param("id")

	user, err := h.service.FindByID(idParam)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	// If no user is found, return null
	if user.ID == "" {
		webResponse := responses.Response{
			Code:   http.StatusOK,
			Status: "OK",
			Data:   nil,
		}
		c.JSON(http.StatusOK, webResponse)
		return
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "OK",
		Data:   convertUserResponse(user),
	}

	c.JSON(http.StatusOK, webResponse)
}

func (h *UserController) CreateUser(c *gin.Context) {
	var userForm requests.UserRequest

	err := c.ShouldBindJSON(&userForm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	user, err := h.service.Create(userForm)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": err.Error(),
		})
		return
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "OK",
		Data:   convertUserResponse(user),
	}

	c.JSON(http.StatusOK, webResponse)
}

func (h *UserController) DepositBalance(c *gin.Context) {
	var depositForm requests.BalanceRequest

	err := c.ShouldBindJSON(&depositForm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	transaction, err := h.service.DepositBalance(depositForm)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": err.Error(),
		})
		return
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "OK",
		Data:   convertTransactionResponse(transaction),
	}

	c.JSON(http.StatusOK, webResponse)
}

func (h *UserController) DeductBalance(c *gin.Context) {
	var depositForm requests.BalanceRequest

	err := c.ShouldBindJSON(&depositForm)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	transaction, err := h.service.DeductBalance(depositForm)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"errors": err.Error(),
		})
		return
	}

	webResponse := responses.Response{
		Code:   http.StatusOK,
		Status: "OK",
		Data:   convertTransactionResponse(transaction),
	}

	c.JSON(http.StatusOK, webResponse)
}
