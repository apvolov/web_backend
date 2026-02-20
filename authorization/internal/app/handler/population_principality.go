package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type EditAreaInput struct {
	Area float64 `json:"area" example:"1200.50"`
}

// DeletePrincipalityFromPopulation godoc
// @Summary      Удалить княжество из заявки
// @Description  Удаляет связь между конкретной заявкой и конкретным княжеством.
// @Tags         population-principalities
// @Param        population_id    path      int  true  "ID заявки"
// @Param        principality_id  path      int  true  "ID княжества"
// @Success      204              "No Content"
// @Failure      400              {object}  ResponseError
// @Failure      500              {object}  ResponseError
// @Router       /api/population-principalities/{population_id}/{principality_id}/delete_principality [delete]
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

// EditPopulationPrincipality godoc
// @Summary      Изменить параметры княжества в заявке
// @Description  Обновляет площадь (area) для конкретного княжества в рамках конкретной заявки.
// @Tags         population-principalities
// @Accept       json
// @Produce      json
// @Param        population_id    path      int            true  "ID заявки"
// @Param        principality_id  path      int            true  "ID княжества"
// @Param        body             body      EditAreaInput  true  "Новая площадь"
// @Success      204              "No Content"
// @Failure      400              {object}  ResponseError
// @Failure      500              {object}  ResponseError
// @Router       /api/population-principalities/{population_id}/{principality_id}/edit [put]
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
