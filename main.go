package main

import (
	"klikcair/config"
	controller "klikcair/controllers"
	transactionRepository "klikcair/repositories/transaction"
	userRepository "klikcair/repositories/user"
	transactionService "klikcair/services/transaction"
	userService "klikcair/services/user"
)

func main() {
	db := config.DatabaseConnection()

	userRepository := userRepository.NewRepository(db)
	userService := userService.NewService(userRepository)
	userController := controller.NewUserController(userService)

	transactionRepository := transactionRepository.NewRepository(db)
	transactionService := transactionService.NewService(transactionRepository)
	transactionController := controller.NewTransactionController(transactionService, userService)

	router := config.NewRouter(userController, transactionController)
	router.Run(":8080")

	// TO DO : buat validation ketika mau deposit dan deduct angka harus positive
	// Buat API untuk get all transaction by user id
}
