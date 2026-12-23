package model

type CheckUser struct {
	Id    int    `db:"id"`
	Email string `db:"email"`
}