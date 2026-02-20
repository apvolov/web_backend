package handler

import (
	"authorization/internal/app/ds"
	"authorization/internal/app/serializer"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type EditPopulationInput struct {
	ResearcherName string `json:"researcher_name" example:"Иван Иванов"`
}

type FinishPopulationInput struct {
	Status string `json:"status" example:"finished"`
}

// GetDraftPopulation godoc
// @Summary      Получить текущую заявку
// @Description  Ищет активную сессию через куку session_id и возвращает черновик пользователя.
// @Tags         populations
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  ResponseError
// @Router       /api/populations/draft [get]
func (h *Handler) GetDraftPopulation(ctx *gin.Context) {
	val, exists := ctx.Get("user")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "сессия не найдена"})
		return
	}

	currentUser := val.(ds.User)

	id, count, err := h.Repository.GetDraftPopulation(currentUser.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":                   id,
		"count_principalities": count,
	})
}

// GetPopulations godoc
// @Summary      Получить список заявок
// @Description  Возвращает список всех заявок с фильтрацией по статусу и временному интервалу. Включает логины пользователя/админа и количество княжеств с рассчитанной популяцией.
// @Tags         populations
// @Accept       json
// @Produce      json
// @Param        status  query     string  false  "Фильтр по статусу: 'deleted', 'draft', 'form', 'finished', 'rejected'"
// @Param        from    query     string  false  "Дата начала интервала (ISO8601, например: 2024-01-01T00:00:00Z)"
// @Param        to      query     string  false  "Дата конца интервала (ISO8601)"
// @Success      200     {array}   map[string]interface{} "Список заявок с calculated_count"
// @Failure      500     {object}  ResponseError
// @Router       /api/populations [get]
func (h *Handler) GetPopulations(c *gin.Context) {
	userVal, exists := c.Get("user")
	if !exists {
		h.errorHandler(c, http.StatusUnauthorized, fmt.Errorf("авторизация обязательна"))
		return
	}

	currentUser, ok := userVal.(ds.User)
	if !ok {
		h.errorHandler(c, http.StatusInternalServerError, fmt.Errorf("ошибка обработки данных пользователя"))
		return
	}

	status := c.Query("status")
	fromStr := c.Query("from")
	toStr := c.Query("to")

	var from, to time.Time

	if fromStr != "" {
		from, _ = time.Parse(time.RFC3339, fromStr)
	}
	if toStr != "" {
		to, _ = time.Parse(time.RFC3339, toStr)
	}

	pops, counts, err := h.Repository.GetPopulations(status, from, to, currentUser)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	result := make([]gin.H, 0)

	for i, p := range pops {
		adminLogin := ""
		if p.AdminID != 0 && p.Admin.Login != "" {
			adminLogin = p.Admin.Login
		}

		userLogin := ""
		if p.User.Login != "" {
			userLogin = p.User.Login
		}

		result = append(result, gin.H{
			"id":               p.ID,
			"create_date":      p.CreateDate,
			"form_date":        p.FormDate,
			"status":           p.Status,
			"user_login":       userLogin,
			"admin_login":      adminLogin,
			"calculated_count": counts[i],
			"researcher_name":  p.ResearcherName,
		})
	}

	c.JSON(http.StatusOK, result)
}

// GetPopulation godoc
// @Summary      Получить детали заявки
// @Description  Возвращает одну заявку и список привязанных к ней княжеств.
// @Tags         populations
// @Produce      json
// @Param        id   path      int  true  "ID заявки"
// @Success      200  {object}  map[string]interface{} "Пример: {population: {}, principalities: []}"
// @Failure      500  {object}  ResponseError
// @Router       /api/populations/{id} [get]
func (h *Handler) GetPopulation(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	population, principalities, err := h.Repository.GetPopulation(uint(id))
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	populationJSON := serializer.PopulationToJSON(population, population.User.Login, population.Admin.Login)

	c.JSON(http.StatusOK, gin.H{
		"population":     populationJSON,
		"principalities": principalities,
	})
}

// EditPopulation godoc
// @Summary      Редактировать заявку
// @Description  Изменяет имя исследователя в заявке.
// @Tags         populations
// @Accept       json
// @Produce      json
// @Param        id    path      int                  true  "ID заявки"
// @Param        body  body      EditPopulationInput  true  "Новое имя"
// @Success      204   "No Content"
// @Failure      400   {object}  ResponseError
// @Failure      403   {object}  ResponseError
// @Router       /api/populations/{id}/edit [put]
func (h *Handler) EditPopulation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, fmt.Errorf("некорректный ID"))
		return
	}

	var input struct {
		Name string `json:"researcher_name"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	_, err = h.Repository.EditPopulation(uint(id), input.Name)
	if err != nil {
		h.errorHandler(c, http.StatusForbidden, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// FormPopulation godoc
// @Summary      Сформировать заявку
// @Description  Переводит заявку из черновика в статус формирования (отправка модератору).
// @Tags         populations
// @Param        id   path      int  true  "ID заявки"
// @Success      204  "No Content"
// @Failure      422  {object}  ResponseError
// @Router       /api/populations/{id}/form [put]
func (h *Handler) FormPopulation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, fmt.Errorf("некорректный ID"))
		return
	}

	_, err = h.Repository.FormPopulation(uint(id))
	if err != nil {
		h.errorHandler(c, http.StatusUnprocessableEntity, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// FinishPopulation godoc
// @Summary      Завершить/отклонить заявку
// @Description  Действие доступно только модератору. Устанавливает финальный статус.
// @Tags         populations
// @Accept       json
// @Produce      json
// @Param        id    path      int                    true  "ID заявки"
// @Param        body  body      FinishPopulationInput  true  "Новый статус"
// @Success      204   "No Content"
// @Failure      403   {object}  ResponseError
// @Router       /api/populations/{id}/finish [put]
func (h *Handler) FinishPopulation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, fmt.Errorf("некорректный ID"))
		return
	}

	userVal, exists := c.Get("user")
	if !exists {
		h.errorHandler(c, http.StatusUnauthorized, fmt.Errorf("пользователь не авторизован"))
		return
	}
	currentUser := userVal.(ds.User)

	if !currentUser.IsAdmin {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "У вас нет прав для завершения заявки. Это действие доступно только модератору",
		})
		return
	}

	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	_, err = h.Repository.FinishPopulation(uint(id), input.Status, currentUser.ID)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// DeletePopulation godoc
// @Summary      Удалить заявку
// @Description  Мягкое удаление заявки (перевод в статус deleted).
// @Tags         populations
// @Param        id   path      int  true  "ID заявки"
// @Success      204  "No Content"
// @Failure      403  {object}  ResponseError
// @Router       /api/populations/{id}/delete [delete]
func (h *Handler) DeletePopulation(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	userVal, _ := c.Get("user")
	currentUser := userVal.(ds.User)

	if err := h.Repository.DeletePopulation(uint(id), currentUser); err != nil {
		h.errorHandler(c, http.StatusForbidden, err)
		return
	}

	c.Status(http.StatusNoContent)
}
