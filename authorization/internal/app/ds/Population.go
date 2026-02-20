package ds

import (
	"time"
)

type Population struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	CreateDate     time.Time `gorm:"not null;default:now()" json:"create_date"`
	FormDate       time.Time `gorm:"null" json:"form_date"`
	FinishDate     time.Time `gorm:"null" json:"finish_date"`
	Status         string    `gorm:"type:varchar(255);not null" json:"status"`
	UserID         uint      `gorm:"not null" json:"user_id"`
	AdminID        uint      `gorm:"null" json:"admin_id"`
	ResearcherName string    `gorm:"type:varchar(255)" json:"researcher_name"`
	User           User      `gorm:"foreignKey:UserID;references:ID" json:"user"`
	Admin          User      `gorm:"foreignKey:AdminID;references:ID" json:"admin"`
}
