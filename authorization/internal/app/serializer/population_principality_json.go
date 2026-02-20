package serializer

import "authorization/internal/app/ds"

type PopulationPrincipalityJSON struct {
	ID                   uint `json:"id"`
	PopulationID         uint `json:"population_id"`
	PrincipalityID       uint `json:"principality_id"`
	Area                 uint `json:"area"`
	CalculatedPopulation uint `json:"calculated_population"`
}

func PopulationPrincipalityToJSON(item ds.PopulationPrincipality) PopulationPrincipalityJSON {
	return PopulationPrincipalityJSON{
		ID:                   item.ID,
		PopulationID:         item.PopulationID,
		PrincipalityID:       item.PrincipalityID,
		Area:                 item.Area,
		CalculatedPopulation: item.CalculatedPopulation,
	}
}

func PopulationPrincipalityFromJSON(ppj PopulationPrincipalityJSON) ds.PopulationPrincipality {
	return ds.PopulationPrincipality{
		ID:                   ppj.ID,
		PopulationID:         ppj.PopulationID,
		PrincipalityID:       ppj.PrincipalityID,
		Area:                 ppj.Area,
		CalculatedPopulation: ppj.CalculatedPopulation,
	}
}

func PopulationPrincipalitiesArrayToJSON(items []ds.PopulationPrincipality) []PopulationPrincipalityJSON {
	result := make([]PopulationPrincipalityJSON, 0, len(items))
	for _, i := range items {
		result = append(result, PopulationPrincipalityToJSON(i))
	}
	return result
}
