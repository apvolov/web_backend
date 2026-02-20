package repository

import (
	"errors"
	"fmt"
	"web_service/internal/app/ds"
	"web_service/internal/app/serializer"
	"web_service/internal/app/session"

	"gorm.io/gorm"
)

// 1. POST — Регистрация
func (r *Repository) CreateUser(userJSON serializer.UserJSON) (ds.User, error) {
	user := serializer.UserFromJSON(userJSON)

	if user.Login == "" || user.Password == "" {
		return ds.User{}, errors.New("логин и пароль обязательны")
	}

	// Проверяем уникальность логина напрямую
	var count int64
	r.db.Model(&ds.User{}).Where("login = ?", user.Login).Count(&count)
	if count > 0 {
		return ds.User{}, fmt.Errorf("пользователь %s уже существует", user.Login)
	}

	user.IsAdmin = false // Базовая роль
	err := r.db.Create(&user).Error
	return user, err
}

// 2. GET — Получение полей (Личный кабинет)
func (r *Repository) GetUserInfo(id uint) (ds.User, error) {
	var user ds.User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.User{}, errors.New("пользователь не найден")
		}
		return ds.User{}, err
	}
	return user, nil
}

// 3. PUT — Изменение данных (Личный кабинет)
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
	if err != nil {
		return ds.User{}, err
	}

	return user, nil
}

// 4. POST — Аутентификация
func (r *Repository) UserSignIn(userJSON serializer.UserJSON) (ds.User, error) {
	var user ds.User

	// Ищем пользователя по логину
	err := r.db.Where("login = ?", userJSON.Login).First(&user).Error
	if err != nil {
		return ds.User{}, errors.New("неверный логин или пароль")
	}

	// Проверяем пароль
	if user.Password != userJSON.Password {
		return ds.User{}, errors.New("неверный логин или пароль")
	}

	// Сохраняем данные в сессию
	s := session.GetCurrentUser()
	s.UserID = user.ID
	if user.IsAdmin {
		s.Role = "admin"
	} else {
		s.Role = "user"
	}

	return user, nil
}

// 5. POST — Деавторизация
func (r *Repository) UserLogOut() error {
	s := session.GetCurrentUser()
	s.UserID = 0
	s.Role = ""
	return nil
}
