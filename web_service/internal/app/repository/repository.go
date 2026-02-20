package repository

import (
	"errors"
	"web_service/internal/app/config"

	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrNotAllowed = errors.New("action not allowed")
)

type Repository struct {
	db     *gorm.DB
	mc     *minio.Client
	config *config.Config
}

func NewRepository(db *gorm.DB, mc *minio.Client, cfg *config.Config) *Repository {
	return &Repository{
		db:     db,
		mc:     mc,
		config: cfg,
	}
}
