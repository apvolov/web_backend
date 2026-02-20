package repository

import (
	"context"
	"errors"
	"fmt"
	"web_service/internal/app/ds"
	"web_service/internal/app/serializer"

	"github.com/minio/minio-go/v7" // используем стандартную библиотеку напрямую
	"gorm.io/gorm"
)

// 1. GET — получение списка с фильтрацией (если name пустой — вернет всё)
func (r *Repository) GetPrincipalities(name string) ([]ds.Principality, error) {
	var principalities []ds.Principality

	query := r.db.Order("id").Where("is_delete = ?", false)

	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}

	err := query.Find(&principalities).Error
	if err != nil {
		return nil, err
	}

	return principalities, nil
}

// 2. GET — получение одной записи
func (r *Repository) GetPrincipality(principalityID uint) (*ds.Principality, error) {
	var principality ds.Principality
	err := r.db.Where("id = ? AND is_delete = ?", principalityID, false).First(&principality).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: principalityID %d", ErrNotFound, principalityID)
		}
		return nil, err
	}
	return &principality, nil
}

// 3. POST — добавление (без изображения)
func (r *Repository) CreatePrincipality(principalityJSON serializer.PrincipalityJSON) (ds.Principality, error) {
	principality := serializer.PrincipalityFromJSON(principalityJSON)

	principality.Image = ""
	principality.IsDelete = false

	err := r.db.Create(&principality).Error
	if err != nil {
		return ds.Principality{}, err
	}
	return principality, nil
}

// 4. PUT — изменение записи
func (r *Repository) EditPrincipality(principalityID uint, principalityJSON serializer.PrincipalityJSON) (ds.Principality, error) {
	var principality ds.Principality

	err := r.db.Where("id = ? AND is_delete = ?", principalityID, false).First(&principality).Error
	if err != nil {
		return ds.Principality{}, fmt.Errorf("%w: principalityID %d", ErrNotFound, principalityID)
	}

	err = r.db.Model(&principality).Updates(serializer.PrincipalityFromJSON(principalityJSON)).Error
	if err != nil {
		return ds.Principality{}, err
	}
	return principality, nil
}

// 5. DELETE — удаление (Soft Delete + Minio)
func (r *Repository) DeletePrincipality(principalityID uint, bucket string) error {
	var principality ds.Principality

	err := r.db.Where("id = ? AND is_delete = ?", principalityID, false).First(&principality).Error
	if err != nil {
		return fmt.Errorf("%w: principalityID %d", ErrNotFound, principalityID)
	}

	if principality.Image != "" {
		err = r.mc.RemoveObject(context.Background(), bucket, principality.Image, minio.RemoveObjectOptions{})
		if err != nil {
			return fmt.Errorf("failed to delete image from minio: %w", err)
		}
	}

	return r.db.Model(&principality).Update("is_delete", true).Error
}

// 6. POST — добавление в заявку-черновик
func (r *Repository) AddPrincipalityToDraftPopulation(populationID uint, principalityID uint) error {
	var p ds.Principality
	if err := r.db.Where("id = ? AND is_delete = ?", principalityID, false).First(&p).Error; err != nil {
		return fmt.Errorf("principality not found")
	}

	return r.db.Create(&ds.PopulationPrincipality{
		PrincipalityID: principalityID,
		PopulationID:   populationID,
	}).Error
}

// 7. POST — добавление изображения
func (r *Repository) AddImage(principalityID uint, fileName string) error {
	return r.db.Model(&ds.Principality{}).Where("id = ? AND is_delete = ?", principalityID, false).Update("image", fileName).Error
}
