package api

import (
	"db_structure/internal/app/dsn"
	"db_structure/internal/app/handler"
	"db_structure/internal/app/repository"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func StartServer() {
	log.Println("Starting server")

	dbDSN := dsn.FromEnv()

	repo, err := repository.NewRepository(dbDSN)
	if err != nil {
		logrus.Error("ошибка инициализации репозитория")
	}

	handler := handler.NewHandler(repo)

	r := gin.Default()

	r.LoadHTMLGlob("templates/*")
	r.Static("/static", "./resources")

	r.GET("/principalities", handler.GetPrincipalities)
	r.GET("/principalities/:id", handler.GetPrincipality)
	r.GET("/population", handler.GetPopulation)

	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
	log.Println("Server down")
}
