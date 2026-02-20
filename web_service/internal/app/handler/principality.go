package handler

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"web_service/internal/app/serializer"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

// 1. GET /principalities - Список с фильтром по имени
func (h *Handler) GetPrincipalities(ctx *gin.Context) {
	name := ctx.Query("name")

	principalities, err := h.Repository.GetPrincipalities(name)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, principalities)
}

// 2. GET /principalities/:id - Одна запись
func (h *Handler) GetPrincipality(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("invalid id format"))
		return
	}

	principality, err := h.Repository.GetPrincipality(uint(id))
	if err != nil {
		h.errorHandler(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, principality)
}

// 3. POST /principalities - Добавление (без картинки)
func (h *Handler) CreatePrincipality(ctx *gin.Context) {
	var input serializer.PrincipalityJSON
	if err := ctx.ShouldBindJSON(&input); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	res, err := h.Repository.CreatePrincipality(input)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, res)
}

// 4. PUT /principalities/:id - Изменение
func (h *Handler) EditPrincipality(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var input serializer.PrincipalityJSON

	if err := ctx.ShouldBindJSON(&input); err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, err)
		return
	}

	res, err := h.Repository.EditPrincipality(uint(id), input)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, res)
}

// 5. DELETE /principalities/:id - Удаление
func (h *Handler) DeletePrincipality(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	// Используем бакет из конфига
	err := h.Repository.DeletePrincipality(uint(id), h.Config.Minio.Bucket)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

// 6. POST /principalities/:id/image - Загрузка изображения в Minio
func (h *Handler) UploadPrincipalityImage(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))

	file, err := ctx.FormFile("image")
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("image file is required"))
		return
	}
	fileName := uuid.New().String() + filepath.Ext(file.Filename)

	reader, err := file.Open()
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}
	defer reader.Close()

	_, err = h.Minio.PutObject(ctx, h.Config.Minio.Bucket, fileName, reader, file.Size, minio.PutObjectOptions{
		ContentType: file.Header.Get("Content-Type"),
	})

	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, fmt.Errorf("failed to upload to minio: %w", err))
		return
	}

	err = h.Repository.AddImage(uint(id), fileName)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "file": fileName})
}

// 7. POST /principalities/:id/add-to-draft-population - добавление услуги в черновик
func (h *Handler) AddPrincipalityToDraftPopulation(ctx *gin.Context) {
	idStr := ctx.Param("id")
	principalityID, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("некорректный ID княжества в URL"))
		return
	}

	populationID, _, err := h.Repository.GetDraftPopulation()
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	if populationID == 0 {
		h.errorHandler(ctx, http.StatusNotFound, fmt.Errorf("черновик заявки не найден"))
		return
	}

	err = h.Repository.AddPrincipalityToDraftPopulation(populationID, uint(principalityID))
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
