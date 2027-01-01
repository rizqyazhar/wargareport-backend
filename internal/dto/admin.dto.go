package dto

type Slas struct {
	Category string `json:"category"`
	Agency   string `json:"agency"`
	Sla      string `json:"sla"`
	Status   string `json:"status"`
}