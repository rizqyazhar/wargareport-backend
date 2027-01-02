package model

import "time"

type Slas struct {
	Category string `db:"category"`
	Agency   string `db:"agency"`
	Sla      string `db:"sla"`
	Status   bool   `db:"status"`
}

type Agency struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	Name         string    `db:"name"`
	Hotline      *string   `db:"hotline"`
	Jurisdiction *string   `db:"jurisdiction"`
	Address      *string   `db:"address"`
	AvgResponse  *float64  `db:"avg_response"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}