package repository

import (
	"authorization/internal/app/ds"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func (r *Repository) CreatePopulation(p ds.Population) (uint, error) {
	if err := r.db.Create(&p).Error; err != nil {
		return 0, err
	}
	return p.ID, nil
}

// 1. GET — иконка корзины
func (r *Repository) GetDraftPopulation(userID uint) (uint, int64, error) {
	var draftPopulation ds.Population
	var count int64

	err := r.db.Where("user_id = ? AND status = ?", userID, "draft").First(&draftPopulation).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, nil
		}
		return 0, 0, err
	}

	r.db.Model(&ds.PopulationPrincipality{}).Where("population_id = ?", draftPopulation.ID).Count(&count)

	return draftPopulation.ID, count, nil
}

// 2. GET — список с фильтрацией по диапазону даты формирования и статусу
func (r *Repository) GetPopulations(status string, dateFrom, dateTo time.Time, user ds.User) ([]ds.Population, []int64, error) {
	if user.ID == 0 {
		return nil, nil, fmt.Errorf("access denied")
	}

	var populations []ds.Population
	query := r.db.Preload("User").Preload("Admin")

	if !user.IsAdmin {
		query = query.Where("user_id = ?", user.ID)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if !dateFrom.IsZero() && !dateTo.IsZero() {
		query = query.Where("form_date BETWEEN ? AND ?", dateFrom, dateTo)
	}

	err := query.Order("id DESC").Find(&populations).Error
	if err != nil {
		return nil, nil, err
	}

	calculatedCounts := make([]int64, len(populations))
	for i, population := range populations {
		var count int64
		r.db.Model(&ds.PopulationPrincipality{}).
			Where("population_id = ?", population.ID).
			Where("calculated_population IS NOT NULL AND calculated_population <> 0").
			Count(&count)
		calculatedCounts[i] = count
	}

	return populations, calculatedCounts, nil
}

// 3. GET — одна запись (поля заявки + ее услуги)
func (r *Repository) GetPopulation(populationID uint) (ds.Population, []map[string]any, error) {
	var population ds.Population
	err := r.db.Preload("User").Preload("Admin").First(&population, populationID).Error
	if err != nil {
		return ds.Population{}, nil, err
	}

	var records []ds.PopulationPrincipality
	err = r.db.Preload("Principality").
		Where("population_id = ?", populationID).
		Find(&records).Error

	if err != nil {
		return ds.Population{}, nil, err
	}

	principalitiesData := make([]map[string]any, 0, len(records))

	for _, record := range records {
		pMap := map[string]any{
			"id":                    record.Principality.ID,
			"name":                  record.Principality.Name,
			"year0":                 record.Principality.Year0,
			"year1":                 record.Principality.Year1,
			"description":           record.Principality.Description,
			"image":                 record.Principality.Image,
			"is_delete":             record.Principality.IsDelete,
			"area":                  record.Area,
			"calculated_population": record.CalculatedPopulation,
		}
		principalitiesData = append(principalitiesData, pMap)
	}

	return population, principalitiesData, nil
}

// 4. PUT — изменение полей заявки по теме
func (r *Repository) EditPopulation(populationID uint, researcherName string) (ds.Population, error) {
	var population ds.Population

	result := r.db.Model(&ds.Population{}).
		Where("id = ? AND status = ?", populationID, "draft").
		Update("researcher_name", researcherName)

	if result.Error != nil {
		return ds.Population{}, result.Error
	}

	if result.RowsAffected == 0 {
		var existCount int64
		r.db.Model(&ds.Population{}).Where("id = ?", populationID).Count(&existCount)

		if existCount == 0 {
			return ds.Population{}, fmt.Errorf("заявка %d не найдена", populationID)
		}
		return ds.Population{}, fmt.Errorf("редактирование запрещено: заявка %d уже не является черновиком", populationID)
	}

	err := r.db.Preload("User").First(&population, populationID).Error
	if err != nil {
		return ds.Population{}, err
	}

	return population, nil
}

// 5. PUT — сформировать создателем (перевод из черновика)
func (r *Repository) FormPopulation(populationID uint) (ds.Population, error) {
	var population ds.Population

	if err := r.db.First(&population, populationID).Error; err != nil {
		return ds.Population{}, fmt.Errorf("заявка не найдена: %w", err)
	}

	if population.Status != "draft" {
		return ds.Population{}, fmt.Errorf("нельзя сформировать заявку в статусе %s", population.Status)
	}

	if population.ResearcherName == "" {
		return ds.Population{}, errors.New("необходимо указать имя исследователя для формирования")
	}

	var records []ds.PopulationPrincipality
	if err := r.db.Where("population_id = ?", populationID).Find(&records).Error; err != nil {
		return ds.Population{}, err
	}

	if len(records) == 0 {
		return ds.Population{}, errors.New("нельзя сформировать заявку: в ней нет княжеств")
	}

	for _, record := range records {
		if record.Area <= 0 {
			return ds.Population{}, fmt.Errorf("для княжества ID %d не указана площадь", record.PrincipalityID)
		}
	}

	err := r.db.Model(&population).Updates(map[string]interface{}{
		"status":    "formed",
		"form_date": time.Now(),
	}).Error

	return population, err
}

// 6. PUT — завершить/отклонить модератором
func (r *Repository) FinishPopulation(populationID uint, nextStatus string, adminID uint) (ds.Population, error) {
	if nextStatus != "finished" && nextStatus != "rejected" {
		return ds.Population{}, errors.New("неверный финальный статус")
	}

	var population ds.Population
	if err := r.db.First(&population, populationID).Error; err != nil {
		return ds.Population{}, err
	}

	if population.Status != "formed" {
		return ds.Population{}, fmt.Errorf("заявка должна быть в статусе 'formed'")
	}

	var k float64
	switch population.ResearcherName {
	case "А. П. Терасов":
		k = 0.32
	case "В. И. Машкова":
		k = 0.46
	case "В. В. Новиков":
		k = 0.12
	default:
		if nextStatus == "finished" {
			return ds.Population{}, fmt.Errorf("неизвестный исследователь: %s", population.ResearcherName)
		}
	}

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if nextStatus == "finished" {
			var records []ds.PopulationPrincipality
			tx.Where("population_id = ?", populationID).Find(&records)

			for _, record := range records {
				calculated := uint(float64(record.Area) * k)

				err := tx.Model(&record).Where("population_id = ? AND principality_id = ?",
					record.PopulationID, record.PrincipalityID).
					Update("calculated_population", calculated).Error

				if err != nil {
					return err
				}
			}
		}

		// Обновляем статус и данные админа
		updates := map[string]interface{}{
			"status":      nextStatus,
			"finish_date": time.Now(),
			"admin_id":    adminID,
		}

		return tx.Model(&population).Updates(updates).Error
	})

	return population, err
}

// 7. DELETE — удаление (дата формирования)
func (r *Repository) DeletePopulation(populationID uint, user ds.User) error {
	query := r.db.Model(&ds.Population{}).Where("id = ? AND status != ?", populationID, "deleted")

	if !user.IsAdmin {
		query = query.Where("user_id = ?", user.ID)
	}

	result := query.Updates(map[string]interface{}{
		"status":      "deleted",
		"finish_date": time.Now(),
	})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("заявка %d не найдена, уже удалена или у вас нет прав на её удаление", populationID)
	}

	return nil
}
