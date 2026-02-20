package ds

type Principality struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"type:varchar(255);not null" json:"name"`
	Year0       string `gorm:"type:varchar(10)" json:"year0"`
	Year1       string `gorm:"type:varchar(10)" json:"year1"`
	Description string `gorm:"type:text" json:"description"`
	Image       string `gorm:"type:varchar(255)" json:"image"`
	IsDelete    bool   `gorm:"type:boolean;default:false" json:"is_delete"`
}
