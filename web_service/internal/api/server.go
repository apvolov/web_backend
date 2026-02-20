package api

import (
	"fmt"
	"log"
	"web_service/internal/app/config"
	"web_service/internal/app/handler"
	"web_service/internal/app/repository"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func StartServer() {
	log.Println("Starting server...")

	cfg, err := config.NewConfig()
	if err != nil {
		logrus.Fatalf("Ошибка загрузки конфига: %v", err)
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		cfg.DB.Host,
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Name,
		cfg.DB.Port,
	)

	fmt.Println("ПОПЫТКА ПОДКЛЮЧЕНИЯ:", dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatalf("Ошибка подключения к БД: %v", err)
	}

	minioClient, err := minio.New(cfg.Minio.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKey, cfg.Minio.SecretKey, ""),
		Secure: cfg.Minio.UseSSL,
	})
	if err != nil {
		logrus.Fatalf("Ошибка подключения к Minio: %v", err)
	}

	repo := repository.NewRepository(db, minioClient, cfg)

	h := handler.NewHandler(repo, minioClient, cfg)

	router := gin.Default()

	h.RegisterStatic(router)
	h.RegisterHandler(router)

	log.Printf("Server is running on %s:%s", cfg.DB.Host, "8080")
	if err := router.Run(":8080"); err != nil {
		logrus.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}
