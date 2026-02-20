package handler

import (
	"authorization/internal/app/config"
	"authorization/internal/app/pkg"
	"authorization/internal/app/repository"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	Repository *repository.Repository
	Minio      *minio.Client
	Config     *config.Config
}

type ResponseError struct {
	Error string `json:"error" example:"описание ошибки"`
}

func NewHandler(r *repository.Repository, mc *minio.Client, cfg *config.Config) *Handler {
	return &Handler{
		Repository: r,
		Minio:      mc,
		Config:     cfg,
	}
}

func (h *Handler) RegisterHandler(router *gin.Engine) {
	api := router.Group("/api")

	api.POST("/users/register", h.Register)
	api.POST("/users/login", h.Login)

	api.GET("/principalities", h.GetPrincipalities)
	api.GET("/principalities/:id", h.GetPrincipality)

	protected := api.Group("/")
	protected.Use(pkg.SetupAuthMiddleware(h.Repository))
	{
		protected.GET("/users/me", h.GetSelf)
		protected.PUT("/users/me", h.UpdateSelf)
		protected.POST("/users/logout", h.Logout)

		protected.POST("/principalities/create", h.CreatePrincipality)
		protected.PUT("/principalities/:id/edit", h.EditPrincipality)
		protected.DELETE("/principalities/:id/delete", h.DeletePrincipality)
		protected.POST("/principalities/:id/image", h.UploadPrincipalityImage)

		protected.GET("/populations/draft", h.GetDraftPopulation)
		protected.GET("/populations", h.GetPopulations)
		protected.GET("/populations/:id", h.GetPopulation)
		protected.POST("/principalities/:id/add-to-draft-population", h.AddPrincipalityToDraftPopulation)

		protected.PUT("/populations/:id/edit", h.EditPopulation)
		protected.PUT("/populations/:id/form", h.FormPopulation)
		protected.PUT("/populations/:id/finish", h.FinishPopulation)
		protected.DELETE("/populations/:id/delete", h.DeletePopulation)

		protected.DELETE("/population-principalities/:population_id/:principality_id/delete_principality", h.DeletePrincipalityFromPopulation)
		protected.PUT("/population-principalities/:population_id/:principality_id/edit", h.EditPopulationPrincipality)
	}
}

func (h *Handler) RegisterStatic(router *gin.Engine) {
	router.Static("/img", "./resources/img")
}

func (h *Handler) errorHandler(ctx *gin.Context, errorStatusCode int, err error) {
	logrus.Errorf("Error [%d]: %s", errorStatusCode, err.Error())

	errorMessage := err.Error()
	if errors.Is(err, repository.ErrNotFound) {
		errorMessage = "Объект не найден"
	} else if errors.Is(err, repository.ErrNotAllowed) {
		errorMessage = "Недостаточно прав для выполнения операции"
	}

	ctx.AbortWithStatusJSON(errorStatusCode, gin.H{
		"error": errorMessage,
	})
}
