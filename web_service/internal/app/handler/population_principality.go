package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 1. DELETE population-principalities/:population_id/:principality_id/delete_principality
func (h *Handler) DeletePrincipalityFromPopulation(ctx *gin.Context) {
	populationID, errorPopulation := strconv.Atoi(ctx.Param("population_id"))
	principalityID, errPrincipality := strconv.Atoi(ctx.Param("principality_id"))

	if errorPopulation != nil || errPrincipality != nil {
		h.errorHandler(ctx, http.StatusBadRequest, strconv.ErrSyntax)
		return
	}

	err := h.Repository.DeletePrincipalityFromPopulation(uint(populationID), uint(principalityID))
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

// 2. PUT /population/:id/principality/:principality_id
func (h *Handler) EditPopulationPrincipality(ctx *gin.Context) {
	populationID, errorPopulation := strconv.Atoi(ctx.Param("population_id"))
	principalityID, errorPrincipality := strconv.Atoi(ctx.Param("principality_id"))

	if errorPopulation != nil || errorPrincipality != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("некорректные ID в URL"))
		return
	}

	var input struct {
		Area float64 `json:"area"`
	}

	if err := ctx.ShouldBindJSON(&input); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	err := h.Repository.EditPopulationPrincipality(uint(populationID), uint(principalityID), input.Area)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
