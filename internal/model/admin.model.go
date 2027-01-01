package model

type Slas struct {
	Category string `db:"category"`
	Agency   string `db:"agency"`
	Sla      string `db:"sla"`
	Status   bool   `db:"status"`
}