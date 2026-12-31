package model

type UserProfileInfo struct {
	Email     string  `db:"email"`
	Fullname  string  `db:"fullname"`
	UrlAvatar *string `db:"urlAvatar"`
	Nik       *string `db:"nik"`
	Phone     string  `db:"phone"`
}