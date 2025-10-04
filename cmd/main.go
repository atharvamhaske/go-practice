package main

import (
	"github.com/atharvamhaske/go-practice/internal/config"
	"github.com/atharvamhaske/go-practice/internal/factory"
	"github.com/atharvamhaske/go-practice/internal/user"
)

func main() {
	// Step 1: Config
	dbConfig := config.DBConfig{
		HOST: "localhost",
		PORT: 5432,
	}

	// Step 2: Factory
	appFactory := factory.NewFactory(dbConfig)

	// Step 3: Service
	userService := user.NewService(appFactory)

	// Step 4: Controller
	userController := user.NewController(userService)

	// Step 5: Simulate "requests"
	userController.HandleCreateUser("Atharva")
	userController.HandleGetUser("Atharva")
}
