package config

import (
	controller "klikcair/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func NewRouter(userController *controller.UserController, transactionController *controller.TransactionController) *gin.Engine {
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	v1 := router.Group("/api/v1")
	v1.GET("/users", userController.FindAllUsers)
	v1.GET("/users/:id", userController.FindUserByID)
	v1.POST("/users", userController.CreateUser)
	v1.POST("/deposit", userController.DepositBalance)

	// Withdraw API
	v1.POST("/withdraw", userController.DeductBalance)

	// Balance Inquiry API
	v1.GET("/inquiry/:id", transactionController.FindByUserID)

	return router
}
