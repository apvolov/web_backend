package handler

import (
	"authorization/internal/app/ds"
	"authorization/internal/app/serializer"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// GetPrincipalities godoc
// @Summary      Получить список княжеств
// @Description  Возвращает список всех княжеств, которые не помечены как удаленные. Поддерживает фильтрацию по названию.
// @Tags         principalities
// @Accept       json
// @Produce      json
// @Param        name  query     string  false  "Фильтр по названию княжества (частичное совпадение)"
// @Success      200   {array}   ds.Principality
// @Failure      500   {object}  ResponseError
// @Router       /api/principalities [get]
func (h *Handler) GetPrincipalities(ctx *gin.Context) {
	name := ctx.Query("name")

	principalities, err := h.Repository.GetPrincipalities(name)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusOK, principalities)
}

// GetPrincipality godoc
// @Summary      Получить детальную информацию о княжестве
// @Description  Возвращает данные одного княжества по его ID. Если княжество помечено как удаленное или не существует, возвращает 404.
// @Tags         principalities
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID княжества"
// @Success      200  {object}  ds.Principality
// @Failure      400  {object} ResponseError
// @Failure      404  {object} ResponseError
// @Router       /api/principalities/{id} [get]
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

// CreatePrincipality godoc
// @Summary      Создать новое княжество
// @Description  Добавляет новую запись о княжестве в базу данных. Поле Image инициализируется пустым, IsDelete устанавливается в false.
// @Tags         principalities
// @Accept       json
// @Produce      json
// @Param        input  body      serializer.PrincipalityJSON  true  "Данные нового княжества"
// @Success      201    {object}  ds.Principality
// @Failure      400    {object} ResponseError
// @Failure      500    {object} ResponseError
// @Router       /api/principalities/create [post]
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

// EditPrincipality godoc
// @Summary      Редактировать княжество
// @Description  Обновляет данные существующего княжества по его ID. Обновляются только те поля, которые переданы в JSON.
// @Tags         principalities
// @Accept       json
// @Produce      json
// @Param        id     path      int                          true  "ID княжества"
// @Param        input  body      serializer.PrincipalityJSON  true  "Новые данные княжества"
// @Success      200    {object}  ds.Principality
// @Failure      400    {object} ResponseError
// @Failure      404    {object} ResponseError
// @Failure      500    {object} ResponseError
// @Router       /api/principalities/{id}/edit [put]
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

// DeletePrincipality godoc
// @Summary      Удалить княжество
// @Description  Выполняет мягкое удаление записи (is_delete = true) и полностью удаляет связанное изображение из хранилища MinIO.
// @Tags         principalities
// @Param        id   path      int  true  "ID княжества"
// @Success      204  "Нет содержимого (успешное удаление)"
// @Failure      404  {object} ResponseError"
// @Failure      500  {object} ResponseError
// @Router       /api/principalities/{id}/delete [delete]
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

// AddPrincipalityToDraftPopulation godoc
// @Summary      Добавить княжество в текущую заявку
// @Description  Находит текущую заявку (Population) и создает связь с указанным княжеством.
// @Tags         principalities
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID княжества"
// @Success      204  "Успешно добавлено"
// @Failure      404  {object} ResponseError
// @Router       /api/principalities/{id}/add-to-draft-population [post]
func (h *Handler) AddPrincipalityToDraftPopulation(ctx *gin.Context) {
	idStr := ctx.Param("id")
	principalityID, err := strconv.Atoi(idStr)
	if err != nil {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("некорректный ID княжества в URL"))
		return
	}

	userVal, exists := ctx.Get("user")
	if !exists {
		h.errorHandler(ctx, http.StatusUnauthorized, fmt.Errorf("пользователь не авторизован"))
		return
	}
	currentUser := userVal.(ds.User)

	populationID, _, err := h.Repository.GetDraftPopulation(currentUser.ID)

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			h.errorHandler(ctx, http.StatusInternalServerError, err)
			return
		}
		err = nil
	}

	if populationID == 0 {
		populationID, err = h.Repository.CreatePopulation(ds.Population{
			UserID: currentUser.ID,
			Status: "draft",
		})
		if err != nil {
			h.errorHandler(ctx, http.StatusInternalServerError, fmt.Errorf("не удалось создать черновик: %v", err))
			return
		}
	}

	err = h.Repository.AddPrincipalityToDraftPopulation(populationID, uint(principalityID))
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

// UploadPrincipalityImage godoc
// @Summary      Загрузить изображение для княжества
// @Description  Принимает файл изображения, генерирует уникальное имя через UUID, сохраняет его в MinIO и обновляет ссылку в БД.
// @Tags         principalities
// @Accept       mpfd
// @Produce      json
// @Param        id     path      int   true  "ID княжества"
// @Param        image  formData  file  true  "Файл изображения (jpg/png)"
// @Success      200    {object}  map[string]string "Успешная загрузка"
// @Failure      400    {object} ResponseError
// @Failure      500    {object} ResponseError
// @Router       /api/principalities/{id}/image [post]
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
