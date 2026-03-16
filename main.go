package main

import (
	"travely/config"
	_ "travely/docs"
	"travely/models"
)

func main() {
	if err := config.InitConfigFile("./"); err != nil {
		panic(err)
	}
	if err := config.InitDB(); err != nil {
		panic(err)
	}

	if err := config.DB.AutoMigrate(
		&models.Profile{},
		&models.ExpiredToken{},
		&models.Stay{},
		&models.Leg{},
		&models.RoutePlanningHeader{},
		&models.RoutePlanningLines{},
		&models.Activity{},
		&models.Relational{},
	); err != nil {
		panic(err)
	}

	// Gin ile ilgili ayarlar burada ele alınacaktır.
	InitApi()
}
