package serializer

import "authorization/internal/app/ds"

type PrincipalityJSON struct {
	ID          uint   `json:"id" swaggerignore:"true"`
	Name        string `json:"name"`
	Year0       string `json:"year0"`
	Year1       string `json:"year1"`
	Description string `json:"description"`
	Image       string `json:"image_url"`
	IsDelete    bool   `json:"is_delete" swaggerignore:"true"`
}

func PrincipalityToJSON(p ds.Principality) PrincipalityJSON {
	return PrincipalityJSON{
		ID:          p.ID,
		Name:        p.Name,
		Year0:       p.Year0,
		Year1:       p.Year1,
		Description: p.Description,
		Image:       p.Image,
		IsDelete:    p.IsDelete,
	}
}

func PrincipalityFromJSON(pJSON PrincipalityJSON) ds.Principality {
	return ds.Principality{
		ID:          pJSON.ID,
		Name:        pJSON.Name,
		Year0:       pJSON.Year0,
		Year1:       pJSON.Year1,
		Description: pJSON.Description,
		Image:       pJSON.Image,
		IsDelete:    pJSON.IsDelete,
	}
}
