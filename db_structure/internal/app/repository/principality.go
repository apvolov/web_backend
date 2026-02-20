package repository

import (
	"db_structure/internal/app/ds"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func (r *Repository) GetPrincipalities() ([]ds.Principality, error) {
	var principalities []ds.Principality
	resultGet := r.db.Where("is_delete = false").Find(&principalities)
	if resultGet.Error != nil {
		return nil, resultGet.Error
	}
	return principalities, nil
}

func (r *Repository) GetPrincipality(id int) (ds.Principality, error) {
	var principality ds.Principality
	resultGet := r.db.First(&principality, id)

	if resultGet.Error != nil {
		return ds.Principality{}, resultGet.Error
	}

	return principality, nil
}

func (r *Repository) GetPrincipalitiesByName(namePattern string) ([]ds.Principality, error) {
	var principalities []ds.Principality
	resultGet := r.db.Where("name ILIKE ? AND is_delete = false", "%"+namePattern+"%").Find(&principalities)
	return principalities, resultGet.Error
}

func (r *Repository) GetPrincipalitiesCountDraftPopulation(draftPopulationID uint) int {
	if draftPopulationID == 0 {
		return 0
	}

	var principalitiesCount int64

	r.db.Model(&ds.PopulationPrincipality{}).
		Where("population_id = ?", draftPopulationID).
		Count(&principalitiesCount)

	return int(principalitiesCount)
}

func (r *Repository) GetDraftPopulationID() uint {
	var population ds.Population

	result := r.db.Where("user_id = ? AND status = ?", 100, "draft").
		Select("id").
		First(&population)

	if result.Error != nil {
		return 0
	}

	return population.ID
}

func (r *Repository) IsDraftPopulation(populationID int) (bool, error) {
	var population ds.Population

	result := r.db.Select("status").First(&population, populationID)

	if result.Error != nil {
		return false, result.Error
	}

	return population.Status == "draft", nil
}

func (r *Repository) createDraftPopulation(userID uint) (ds.Population, error) {
	newDraftPopulation := ds.Population{
		Status:     "draft",
		CreateDate: time.Now(),
		UserID:     userID,
	}

	result := r.db.Create(&newDraftPopulation)
	return newDraftPopulation, result.Error
}

func (r *Repository) AddPrincipalityToDraftPopulation(principalityID uint, userID uint) error {
	// Ищем существующую черновую заявку.
	var existingDraftPopulation ds.Population

	result := r.db.Where("user_id = ? AND status = ?", userID, "draft").
		First(&existingDraftPopulation)

	var population ds.Population

	if result.Error == gorm.ErrRecordNotFound {
		population, result.Error = r.createDraftPopulation(userID)

		if result.Error != nil {
			return result.Error
		}
	} else if result.Error != nil {
		return result.Error
	} else {
		population = existingDraftPopulation
	}

	// Проверяем, не добавлено ли уже это княжество.
	var existingLink ds.PopulationPrincipality

	err := r.db.Where("population_id = ? AND principality_id = ?", population.ID, principalityID).
		First(&existingLink).Error

	if err == nil {
		logrus.Infof("Княжество %d уже в заявке %d", principalityID, population.ID)
		return nil
	}

	if err != gorm.ErrRecordNotFound {
		return err
	}

	var principality ds.Principality

	if err := r.db.First(&principality, principalityID).Error; err != nil {
		return err
	}

	newLink := ds.PopulationPrincipality{
		PopulationID:   population.ID,
		PrincipalityID: principalityID,
	}

	return r.db.Create(&newLink).Error
}

func (r *Repository) DeletePopulationSQL(populationID uint) error {
	sql := `UPDATE populations SET status = 'deleted' WHERE id = $1`
	result := r.db.Exec(sql, populationID)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		logrus.Warnf("Заявка c ID %d не найдена для удаления", populationID)
	}

	logrus.Infof("Заявка c ID %d помечена как удаленная", populationID)
	return nil
}

func (r *Repository) GetPrincipalitiesPopulation(populationID int) ([]ds.PopulationPrincipality, error) {
	var principalitiesPopulation []ds.PopulationPrincipality

	err := r.db.Where("population_id = ?", populationID).
		Preload("Principality").
		Find(&principalitiesPopulation).Error

	if err != nil {
		return nil, err
	}

	return principalitiesPopulation, nil
}
