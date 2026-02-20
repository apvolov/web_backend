package handler

import (
	"net/http"
	"strconv"

	"db_structure/internal/app/ds"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (h *Handler) GetPrincipalities(ctx *gin.Context) {
	var principalities []ds.Principality
	var err error

	searchQuery := ctx.Query("query")

	if searchQuery == "" {
		principalities, err = h.Repository.GetPrincipalities()
		if err != nil {
			logrus.Error(err)
		}
	} else {
		principalities, err = h.Repository.GetPrincipalitiesByName(searchQuery)
		if err != nil {
			logrus.Error(err)
		}
	}

	draftPopulationID := h.Repository.GetDraftPopulationID()
	principalitiesCount := h.Repository.GetPrincipalitiesCountDraftPopulation(draftPopulationID)

	ctx.HTML(http.StatusOK, "index.html", gin.H{
		"principalities":       principalities,
		"query":                searchQuery,
		"principalities_count": principalitiesCount,
		"draft_population_id":  draftPopulationID,
	})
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

func (h *Handler) GetPopulation(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		ctx.Redirect(http.StatusSeeOther, "/principalities")
		return
	}

	isDraft, err := h.Repository.IsDraftPopulation(id)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}
	if !isDraft {
		ctx.Redirect(http.StatusSeeOther, ctx.Request.Referer())
		return
	}

	principalitiesPopulation, err := h.Repository.GetPrincipalitiesPopulation(id)
	if err != nil {
		logrus.Error(err)
	}

	ctx.HTML(http.StatusOK, "population.html", gin.H{
		"principalities_population": principalitiesPopulation,
		"population_id":             id,
	})
}

func (h *Handler) AddPrincipalityToDraftPopulation(ctx *gin.Context) {
	principalityIDStr := ctx.PostForm("principality_id")
	principalityID, err := strconv.Atoi(principalityIDStr)

	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	userID := uint(100)

	err = h.Repository.AddPrincipalityToDraftPopulation(uint(principalityID), userID)

	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Redirect(http.StatusSeeOther, ctx.Request.Referer())
}

func (h *Handler) DeletePopulation(ctx *gin.Context) {
	populationIDStr := ctx.PostForm("population_id")
	populationID, err := strconv.Atoi(populationIDStr)

	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	// Логическое удаление через SQL (не ORM)
	err = h.Repository.DeletePopulationSQL((uint(populationID)))
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Redirect(http.StatusSeeOther, "/principalities")
}
