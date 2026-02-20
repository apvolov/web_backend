package repository

import (
	"errors"
	"fmt"
	"time"
	"web_service/internal/app/ds"
	"web_service/internal/app/session"

	"gorm.io/gorm"
)

const populationDensity = 120.0

// 1. GET — иконка корзины
func (r *Repository) GetDraftPopulation() (uint, int64, error) {
	currentUser := session.GetCurrentUser()
	if currentUser == nil || currentUser.UserID == 0 {
		return 0, 0, errors.New("пользователь не найден в текущей сессии")
	}

	var draftPopulation ds.Population
	var countPrincipalitiesDraftPopulation int64

	err := r.db.Where("user_id = ? AND status = ?", currentUser.UserID, "draft").First(&draftPopulation).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, nil
		}
		return 0, 0, err
	}

	err = r.db.Model(&ds.PopulationPrincipality{}).
		Where("population_id = ?", draftPopulation.ID).
		Count(&countPrincipalitiesDraftPopulation).Error

	if err != nil {
		return draftPopulation.ID, 0, err
	}

	return draftPopulation.ID, countPrincipalitiesDraftPopulation, nil
}

// 2. GET — список с фильтрацией по диапазону даты формирования и статусу
func (r *Repository) GetPopulationsList(status string, dateFrom, dateTo time.Time) ([]ds.Population, []int64, error) {
	var populations []ds.Population
	query := r.db.Preload("User").Preload("Admin")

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

	for i, pop := range populations {
		var count int64
		err := r.db.Model(&ds.PopulationPrincipality{}).
			Where("population_id = ? AND calculated_population > 0", pop.ID).
			Count(&count).Error

		if err != nil {
			return nil, nil, err
		}
		calculatedCounts[i] = count
	}

	return populations, calculatedCounts, nil
}

// 3. GET — одна запись (поля заявки + ее услуги)
func (r *Repository) GetPopulation(populationID uint) (ds.Population, []ds.Principality, error) {
	var population ds.Population

	err := r.db.Preload("User").Preload("Admin").First(&population, populationID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ds.Population{}, nil, fmt.Errorf("%w: заявка %d", ErrNotFound, populationID)
		}
		return ds.Population{}, nil, err
	}

	var populationPrincipalityRecords []ds.PopulationPrincipality
	err = r.db.Preload("Principality").
		Where("population_id = ?", populationID).
		Find(&populationPrincipalityRecords).Error

	if err != nil {
		return ds.Population{}, nil, err
	}

	principalities := make([]ds.Principality, 0, len(populationPrincipalityRecords))
	for _, record := range populationPrincipalityRecords {
		if record.Principality.ID != 0 {
			principalities = append(principalities, record.Principality)
		}
	}

	return population, principalities, nil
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

	// Проверяем наличие княжеств и заполненность площадей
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

	// Просто меняем статус. Расчетов здесь больше нет.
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
func (r *Repository) DeletePopulation(populationID uint) error {
	result := r.db.Model(&ds.Population{}).
		Where("id = ? AND status != ?", populationID, "deleted").
		Updates(map[string]interface{}{
			"status":      "deleted",
			"finish_date": time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("заявка %d не найдена или уже удалена", populationID)
	}

	return nil
}
