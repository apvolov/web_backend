package main

import (
	"db_structure/internal/app/ds"
	"db_structure/internal/app/dsn"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	err = db.AutoMigrate(
		// &ds.User{},
		// &ds.Principality{},
		// &ds.Population{},
		&ds.PopulationPrincipality{},
	)
	if err != nil {
		panic("cant migrate db")
	}
}
