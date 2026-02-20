package pkg

import (
	"authorization/internal/app/ds"
	"authorization/internal/app/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupAuthMiddleware(repo *repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie("session_id")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "необходима авторизация (кука не найдена)"})
			c.Abort()
			return
		}

		user, err := repo.CheckSession(sessionID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "сессия недействительна или истекла"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func RoleRequired(isAdminRequired bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "пользователь не найден"})
			c.Abort()
			return
		}

		user := val.(ds.User)

		if isAdminRequired && !user.IsAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "у вас нет прав модератора для этого действия"})
			c.Abort()
			return
		}

		c.Next()
	}
}
