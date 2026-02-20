package handler

import (
	"net/http"
	"web_service/internal/app/serializer"
	"web_service/internal/app/session"

	"github.com/gin-gonic/gin"
)

// 1. POST /register — Регистрация нового пользователя
func (h *Handler) Register(c *gin.Context) {
	var input serializer.UserJSON
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	user, err := h.Repository.CreateUser(input)
	if err != nil {
		h.errorHandler(c, http.StatusConflict, err)
		return
	}

	c.JSON(http.StatusCreated, serializer.UserToJSON(user))
}

// 2. GET /me — Личный кабинет (получение данных текущего пользователя)
func (h *Handler) GetSelf(c *gin.Context) {
	s := session.GetCurrentUser()
	if s.UserID == 0 {
		h.errorHandler(c, http.StatusUnauthorized, gin.Error{Err: http.ErrNoCookie})
		return
	}

	user, err := h.Repository.GetUserInfo(s.UserID)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, serializer.UserToJSON(user))
}

// 3. PUT /me — Редактирование профиля
func (h *Handler) UpdateSelf(c *gin.Context) {
	s := session.GetCurrentUser()
	if s.UserID == 0 {
		h.errorHandler(c, http.StatusUnauthorized, gin.Error{Err: http.ErrNoCookie})
		return
	}

	var input serializer.UserJSON
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	user, err := h.Repository.EditUserInfo(s.UserID, input)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, serializer.UserToJSON(user))
}

// 4. POST /login — Вход в систему
func (h *Handler) Login(c *gin.Context) {
	var input serializer.UserJSON
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	user, err := h.Repository.UserSignIn(input)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "успешный вход",
		"user":    serializer.UserToJSON(user),
	})
}

// 5. POST /logout — Выход из системы
func (h *Handler) Logout(c *gin.Context) {
	if err := h.Repository.UserLogOut(); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "успешный выход"})
}
