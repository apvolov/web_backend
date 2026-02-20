package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
	"web_service/internal/app/serializer"
	"web_service/internal/app/session"

	"github.com/gin-gonic/gin"
)

// 1. GET /draft_population
func (h *Handler) GetDraftPopulation(c *gin.Context) {
	id, count, err := h.Repository.GetDraftPopulation()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                   id,
		"count_principalities": count,
	})
}

// 2. GET /populations
func (h *Handler) GetPopulations(c *gin.Context) {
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

	pops, counts, err := h.Repository.GetPopulationsList(status, from, to)
	if err != nil {
		h.errorHandler(c, http.StatusInternalServerError, err)
		return
	}

	var result []gin.H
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

// 3. GET /populations/:id - Одна запись с услугами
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

// 4. PUT /populations/:id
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

// 5. PUT /populations/:id/form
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

// 6. PUT /populations/:id/status
func (h *Handler) FinishPopulation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, fmt.Errorf("некорректный ID"))
		return
	}

	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	currentAdmin := session.GetCurrentAdmin()

	_, err = h.Repository.FinishPopulation(uint(id), input.Status, currentAdmin.UserID)
	if err != nil {
		h.errorHandler(c, http.StatusBadRequest, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// 7. DELETE /populations/:id - Удаление
func (h *Handler) DeletePopulation(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.Repository.DeletePopulation(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
