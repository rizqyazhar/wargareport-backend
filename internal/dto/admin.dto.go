package dto

type Slas struct {
	Category string `json:"category"`
	Agency   string `json:"agency"`
	Sla      string `json:"sla"`
	Status   bool   `json:"status"`
}

type CreateAgencyReq struct {
	Email        string   `json:"email" binding:"required,email,max=255"`
	Name         string   `json:"name" binding:"required,max=150"`
	Hotline      *string  `json:"hotline" binding:"omitempty,max=30"`
	Jurisdiction *string  `json:"jurisdiction"`
	Address      *string  `json:"address"`
	AvgResponse  *float64 `json:"avg_response" binding:"omitempty,min=0"`
}

type AgencyResponse struct {
	ID           string   `json:"id"`
	Email        string   `json:"email"`
	Name         string   `json:"name"`
	Hotline      *string  `json:"hotline"`
	Jurisdiction *string  `json:"jurisdiction"`
	Address      *string  `json:"address"`
	AvgResponse  *float64 `json:"avg_response"`
	OpenCases    int      `json:"open_cases"`
}

type UpdateAgencyReq struct {
	Email        string   `json:"email" binding:"required,email,max=255"`
	Name         string   `json:"name" binding:"required,max=150"`
	Hotline      *string  `json:"hotline" binding:"omitempty,max=30"`
	Jurisdiction *string  `json:"jurisdiction"`
	Address      *string  `json:"address"`
	AvgResponse  *float64 `json:"avg_response" binding:"omitempty,min=0"`
}