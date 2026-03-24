package dto

type UserReportDTO struct {
	ReporterID uint   `json:"reporter_id"`
	Reporter   string `json:"reporter"`

	ReportedID uint   `json:"reported_id"`
	Reported   string `json:"reported"`
	Reason     string `json:"reason"`
}
