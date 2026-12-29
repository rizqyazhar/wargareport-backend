package model

type CheckUser struct {
	Id    int    `db:"id"`
	Email string `db:"email"`
}

type LoginUser struct {
	Id       string
	Email    string
	Fullname string
	Password string
	Role     string
}