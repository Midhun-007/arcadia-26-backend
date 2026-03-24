package model

import (
	"gorm.io/gorm"
)

type Report struct {
	gorm.Model

	ReporterID uint   `gorm:"not null;uniqueIndex:idx_report_once"`
	Reporter   string `gorm:"type:varchar(100);not null"`

	ReportedID uint   `gorm:"not null;uniqueIndex:idx_report_once"`
	Reported   string `gorm:"type:varchar(100);not null"`

	Reason string `gorm:"type:varchar(255);not null"`

	Status string `gorm:"type:varchar(20);default:'pending'"`
}
