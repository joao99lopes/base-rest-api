package main

import (
	"log"

	"base-rest-app/internal/application/services"
	postgres2 "base-rest-app/internal/infrastructure/db/postgres"
	"base-rest-app/internal/interface/api/rest"

	_ "github.com/jinzhu/gorm/dialects/postgres"
	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=joao password=joao dbname=brainz port=5432"
	port := ":8080"

	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	//gormDB.AutoMigrate()

	userRepo := postgres2.NewGormUserRepository(gormDB)
	idempotencyRepo := postgres2.NewIdempotencyRepository(gormDB)

	userService := services.NewUserService(userRepo, idempotencyRepo)

	e := echo.New()
	rest.NewHomeController(e)
	rest.NewUserController(e, userService)

	if err := e.Start(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
