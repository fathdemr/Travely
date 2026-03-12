package main

import (
	"travely/config"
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
		&models.Transport{},
		&models.Route{},
		&models.Place{},
		&models.Relational{},
	); err != nil {
		panic(err)
	}

	// Gin ile ilgili ayarlar burada ele alınacaktır.
	InitApi()
}
