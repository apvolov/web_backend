package handler

import (
	"backend_design/internal/app/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	Repository *repository.Repository
}

func NewHandler(r *repository.Repository) *Handler {
	return &Handler{
		Repository: r,
	}
}

func (h *Handler) GetPrincipality(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		logrus.Error(err)
	}

	principality, err := h.Repository.GetPrincipality(id)
	if err != nil {
		logrus.Error(err)
	}

	ctx.HTML(http.StatusOK, "principality.html", gin.H{
		"principality": principality,
	})
}

func (h *Handler) GetPrincipalities(ctx *gin.Context) {
	var arrPrincipalities []repository.Principality
	var err error

	searchQuery := ctx.Query("query")

	if searchQuery == "" {
		arrPrincipalities, err = h.Repository.GetPrincipalities()
		if err != nil {
			logrus.Error(err)
		}
	} else {
		arrPrincipalities, err = h.Repository.GetPrincipalitiesByName(searchQuery)
		if err != nil {
			logrus.Error(err)
		}
	}

	// Вычисляем количество княжеств в заявке
	population := h.Repository.GetPopulation(1)
	principalitiesCount := len(population.ArrPopulationPrincipalities)

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"principalities":           arrPrincipalities,
		"query":                    searchQuery,
		"principalitiesPopulation": principalitiesCount,
	})
}

func (h *Handler) GetPopulation(ctx *gin.Context) {
	PopulationID := 1

	population := h.Repository.GetPopulation(PopulationID)
	principalities := h.Repository.GetArrPrincipalitiesPopulation(PopulationID)

	squares := make(map[int]int)
	for _, pp := range population.ArrPopulationPrincipalities {
		squares[pp.PrincipalityID] = pp.Area
	}

	ctx.HTML(http.StatusOK, "population.html", gin.H{
		"population":     population,
		"principalities": principalities,
		"squares":        squares,
	})
}
