package repository

import (
	"authorization/internal/app/config"
	"authorization/internal/app/ds"
	"context"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

var (
	ErrNotFound   = errors.New("record not found")
	ErrNotAllowed = errors.New("action not allowed")
)

type Repository struct {
	db    *gorm.DB
	redis *redis.Client
	minio *minio.Client
	cfg   *config.Config
}

func NewRepository(db *gorm.DB, rdb *redis.Client, minio *minio.Client, cfg *config.Config) *Repository {
	return &Repository{
		db:    db,
		redis: rdb,
		minio: minio,
		cfg:   cfg,
	}
}

func (r *Repository) CreateSession(sessionID string, userID uint) error {
	return r.redis.Set(context.Background(), sessionID, userID, 24*time.Hour).Err()
}

func (r *Repository) DeleteSession(sessionID string) error {
	return r.redis.Del(context.Background(), sessionID).Err()
}

func (r *Repository) CheckSession(sessionID string) (ds.User, error) {
	ctx := context.Background()

	userID, err := r.redis.Get(ctx, sessionID).Uint64()
	if err == redis.Nil {
		return ds.User{}, ErrNotFound // Используем твою переменную
	} else if err != nil {
		return ds.User{}, err
	}

	var user ds.User
	if err := r.db.First(&user, uint(userID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.User{}, ErrNotFound
		}
		return ds.User{}, err
	}

	return user, nil
}
