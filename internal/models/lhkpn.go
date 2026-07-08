package models

type LHKPNInfo struct {
	OfficialName string `json:"official_name,omitempty"`
	Institution  string `json:"institution,omitempty"`
	WorkUnit     string `json:"work_unit,omitempty"`
	Position     string `json:"position,omitempty"`
	ReportDate   string `json:"report_date,omitempty"`
	ReportType   string `json:"report_type,omitempty"`
	TotalWealth  string `json:"total_wealth,omitempty"`
	ReportID     string `json:"report_id,omitempty"`
}