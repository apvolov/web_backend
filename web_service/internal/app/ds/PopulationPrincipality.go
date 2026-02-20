package ds

type PopulationPrincipality struct {
	ID                   uint         `gorm:"primaryKey" json:"id"`
	PopulationID         uint         `gorm:"not null;uniqueIndex:idx_population_principality" json:"population_id"`
	PrincipalityID       uint         `gorm:"not null;uniqueIndex:idx_population_principality" json:"principality_id"`
	Area                 uint         `gorm:"not null" json:"area"`
	CalculatedPopulation uint         `gorm:"not null" json:"calculated_population"`
	Principality         Principality `gorm:"foreignKey:PrincipalityID;references:ID" json:"principality"`
	Population           Population   `gorm:"foreignKey:PopulationID;references:ID" json:"population"`
}
