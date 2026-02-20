package serializer

import (
	"authorization/internal/app/ds"

	"time"
)

type PopulationJSON struct {
	ID             uint       `json:"id"`
	CreateDate     time.Time  `json:"create_date"`
	FormDate       *time.Time `json:"form_date"`
	FinishDate     *time.Time `json:"finish_date"`
	Status         string     `json:"status"`
	UserLogin      string     `json:"user_login"`
	AdminLogin     *string    `json:"admin_login"`
	ResearcherName string     `json:"researcher_name"`
}

type StatusJSON struct {
	Status string `json:"status"`
}

func PopulationToJSON(p ds.Population, userLogin string, adminLogin string) PopulationJSON {
	var formDate, finishDate *time.Time

	if !p.FormDate.IsZero() {
		formDate = &p.FormDate
	}

	if !p.FinishDate.IsZero() {
		finishDate = &p.FinishDate
	}

	var admLogin *string

	if adminLogin != "" {
		admLogin = &adminLogin
	}

	return PopulationJSON{
		ID:             p.ID,
		Status:         p.Status,
		CreateDate:     p.CreateDate,
		FormDate:       formDate,
		FinishDate:     finishDate,
		UserLogin:      userLogin,
		AdminLogin:     admLogin,
		ResearcherName: p.ResearcherName,
	}
}

func PopulationFromJSON(pj PopulationJSON) ds.Population {
	pop := ds.Population{
		ID:             pj.ID,
		Status:         pj.Status,
		CreateDate:     pj.CreateDate,
		ResearcherName: pj.ResearcherName,
	}
	if pj.FormDate != nil {
		pop.FormDate = *pj.FormDate
	}
	if pj.FinishDate != nil {
		pop.FinishDate = *pj.FinishDate
	}
	return pop
}
