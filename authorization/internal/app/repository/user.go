package repository

import (
	"authorization/internal/app/ds"
	"authorization/internal/app/serializer"
	"context"
	"errors"
	"fmt"
)

var ctx = context.Background()

// 1. POST — Регистрация
func (r *Repository) CreateUser(userJSON serializer.UserJSON) (ds.User, error) {
	user := serializer.UserFromJSON(userJSON)

	if user.Login == "" || user.Password == "" {
		return ds.User{}, errors.New("логин и пароль обязательны")
	}

	var count int64
	r.db.Model(&ds.User{}).Where("login = ?", user.Login).Count(&count)
	if count > 0 {
		return ds.User{}, fmt.Errorf("пользователь %s уже существует", user.Login)
	}

	user.IsAdmin = false
	err := r.db.Create(&user).Error
	return user, err
}

// 4. POST — аутентификация
func (r *Repository) Login(userJSON serializer.UserJSON) (ds.User, error) {
	var user ds.User

	err := r.db.Where("login = ?", userJSON.Login).First(&user).Error
	if err != nil {
		return ds.User{}, errors.New("неверный логин или пароль")
	}

	if user.Password != userJSON.Password {
		return ds.User{}, errors.New("неверный логин или пароль")
	}

	return user, nil
}

// 4. POST — деавторизация
func (r *Repository) UserLogOut(sessionID string) error {
	return r.redis.Del(ctx, sessionID).Err()
}

// 5. Личный кабинет (без изменений)
func (r *Repository) GetUserInfo(id uint) (ds.User, error) {
	var user ds.User
	err := r.db.First(&user, id).Error
	return user, err
}

// 6. Личный кабинет (без изменений)
func (r *Repository) EditUserInfo(id uint, userJSON serializer.UserJSON) (ds.User, error) {
	var user ds.User
	if err := r.db.First(&user, id).Error; err != nil {
		return ds.User{}, err
	}

	updates := serializer.UserFromJSON(userJSON)
	if !user.IsAdmin {
		updates.IsAdmin = false
	}

	err := r.db.Model(&user).Updates(updates).Error
	return user, err
}
