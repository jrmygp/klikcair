package main

import (
	"klikcair/config"
	userController "klikcair/controllers"
	userRepository "klikcair/repositories/user"
	userService "klikcair/services/user"
)

func main() {
	db := config.DatabaseConnection()

	repository := userRepository.NewRepository(db)
	service := userService.NewService(repository)
	controller := userController.NewController(service)

	router := config.NewRouter(controller)
	router.Run(":8080")
}
