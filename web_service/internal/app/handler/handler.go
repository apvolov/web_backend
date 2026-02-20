package handler

import (
	"errors"
	"web_service/internal/app/config"
	"web_service/internal/app/repository"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	Repository *repository.Repository
	Minio      *minio.Client  // Оставляем для загрузки фото напрямую
	Config     *config.Config // Оставляем для доступа к имени бакета
}

// Конструктор
func NewHandler(r *repository.Repository, mc *minio.Client, cfg *config.Config) *Handler {
	return &Handler{
		Repository: r,
		Minio:      mc,
		Config:     cfg,
	}
}

// Регистрация всех маршрутов API
func (h *Handler) RegisterHandler(router *gin.Engine) {
	// Principality (Княжества)
	router.GET("/api/principalities", h.GetPrincipalities)
	router.GET("/api/principalities/:id", h.GetPrincipality)
	router.POST("/api/principalities/create-principality", h.CreatePrincipality)
	router.PUT("/api/principalities/:id/edit-principality", h.EditPrincipality)
	router.DELETE("/api/principalities/:id/delete-principality", h.DeletePrincipality)
	router.POST("/api/principalities/:id/add-to-draft-population", h.AddPrincipalityToDraftPopulation)
	router.POST("/api/principalities/:id/image", h.UploadPrincipalityImage)

	// Population (Заявки)
	router.GET("/api/populations", h.GetPopulations)
	router.GET("/api/populations/draft", h.GetDraftPopulation)
	router.GET("/api/populations/:id", h.GetPopulation)
	router.PUT("/api/populations/:id/edit-population", h.EditPopulation)
	router.PUT("/api/populations/:id/form", h.FormPopulation)
	router.PUT("/api/populations/:id/finish", h.FinishPopulation)
	router.DELETE("/api/populations/:id/delete-population", h.DeletePopulation)

	// Population–Principality связи (Many-to-Many)
	router.DELETE("/api/population-principalities/:population_id/:principality_id/delete_principality", h.DeletePrincipalityFromPopulation)
	router.PUT("/api/population-principalities/:population_id/:principality_id/edit", h.EditPopulationPrincipality)

	// Users (Пользователи)
	router.POST("/api/users/register", h.Register)
	router.GET("/api/users/me", h.GetSelf)
	router.PUT("/api/users/me", h.UpdateSelf)
	router.POST("/api/users/signin", h.Login)
	router.POST("/api/users/signout", h.Logout)
}

// Регистрация статических ресурсов
func (h *Handler) RegisterStatic(router *gin.Engine) {
	router.Static("/img", "./resources/img")
}

// Унифицированная обработка ошибок
func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	logrus.Error(err.Error())

	var errorMessage string

	// Маппинг ошибок репозитория на понятные сообщения
	if errors.Is(err, repository.ErrNotFound) {
		errorMessage = "Не найдено"
	} else if errors.Is(err, repository.ErrNotAllowed) {
		errorMessage = "Доступ запрещён"
	} else {
		errorMessage = err.Error()
	}

	ctx.JSON(errorStatusCode, gin.H{
		"status":      "error",
		"description": errorMessage,
	})
}
