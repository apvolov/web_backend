package handler

import (
	"authorization/internal/app/ds"
	"authorization/internal/app/serializer"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LoginResponse struct {
	Message string              `json:"message" example:"успешный вход"`
	User    serializer.UserJSON `json:"user"`
}

// Register godoc
// @Summary      Регистрация
// @Description  Создает нового пользователя
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        input  body      serializer.UserJSON  true  "Данные пользователя"
// @Success      200    {object}  serializer.UserJSON
// @Failure      400    {object}  ResponseError
// @Failure      409    {object}  ResponseError
// @Router       /api/users/register [post]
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

// GetSelf godoc
// @Summary      Личный кабинет
// @Description  Получение данных текущего пользователя из сессии
// @Tags         users
// @Produce      json
// @Success      200    {object}  serializer.UserJSON
// @Failure      401    {object}  ResponseError
// @Router       /api/users/me [get]
func (h *Handler) GetSelf(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return
	}

	user := userVal.(ds.User)
	c.JSON(http.StatusOK, serializer.UserToJSON(user))
}

// UpdateSelf godoc
// @Summary      Редактирование профиля
// @Description  Обновляет данные текущего пользователя
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        input  body      serializer.UserJSON  true  "Новые данные"
// @Success      200    {object}  serializer.UserJSON
// @Failure      400    {object}  ResponseError
// @Failure      401    {object}  ResponseError
// @Router       /api/users/me [put]
func (h *Handler) UpdateSelf(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return
	}
	currentUser := userVal.(ds.User)

	var input serializer.UserJSON
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	// Передаем ID из контекста, а не из глобальной сессии
	user, err := h.Repository.EditUserInfo(currentUser.ID, input)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, serializer.UserToJSON(user))
}

// Login godoc
// @Summary      Вход
// @Description  Аутентификация и создание сессии в Redis
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        input  body      serializer.UserJSON  true  "Логин и пароль"
// @Success      200    {object}  LoginResponse
// @Failure      400    {object}  ResponseError
// @Failure      401    {object}  ResponseError
// @Router       /api/users/login [post]
func (h *Handler) Login(c *gin.Context) {
	var input serializer.UserJSON
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	user, err := h.Repository.Login(input)
	if err != nil {
		h.errorHandler(c, http.StatusUnauthorized, err)
		return
	}

	sessionID := uuid.NewString()

	err = h.Repository.CreateSession(sessionID, user.ID)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)

	c.SetCookie("session_id", sessionID, 3600*24, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "успешный вход",
		"user":    serializer.UserToJSON(user),
	})
}

// Logout godoc
// @Summary      Выход
// @Description  Удаление сессии из Redis и очистка куки
// @Tags         users
// @Produce      json
// @Success      200    {object}  map[string]string "message: успешный выход"
// @Failure      500    {object}  ResponseError
// @Router       /api/users/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	sessionID, err := c.Cookie("session_id")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "сессия уже отсутствует"})
		return
	}

	if err := h.Repository.DeleteSession(sessionID); err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	c.SetCookie("session_id", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "успешный выход"})
}
