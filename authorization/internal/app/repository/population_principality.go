package repository

import (
	"authorization/internal/app/ds"
	"fmt"
)

// 1. DELETE — удаление из заявки
func (r *Repository) DeletePrincipalityFromPopulation(populationID uint, principalityID uint) error {
	result := r.db.Where("population_id = ? AND principality_id = ?", populationID, principalityID).
		Delete(&ds.PopulationPrincipality{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("связь между заявкой %d и княжеством %d не найдена", populationID, principalityID)
	}

	return nil
}

// 2. PUT — изменение количества/порядка/значения в м-м
func (r *Repository) EditPopulationPrincipality(populationID uint, principalityID uint, newArea float64) error {
	result := r.db.Model(&ds.PopulationPrincipality{}).
		Where("population_id = ? AND principality_id = ?", populationID, principalityID).
		Updates(map[string]interface{}{
			"area":                  newArea,
			"calculated_population": 0, // Сбрасываем старый расчет, если он был
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("не удалось найти запись для обновления (ID заявки: %d, ID княжества: %d)", populationID, principalityID)
	}

	return nil
}
