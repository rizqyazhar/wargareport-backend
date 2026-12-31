package dto

type UserProfileInfo struct {
	Email     string  `json:"email"`
	Fullname  string  `json:"fullname"`
	UrlAvatar *string `json:"url_avatar"`
	Nik       *string `json:"nik"`
	Phone     string  `json:"phone"`
}