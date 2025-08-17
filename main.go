package main

import "klikcair/config"

func main() {
	config.DatabaseConnection()

	router := config.NewRouter()
	router.Run(":8080")
}
