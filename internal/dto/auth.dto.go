package dto

type RegisterReq struct {
	Email    string  `json:"email" binding:"required,email"`
	Fullname string  `json:"fullname" binding:"required"`
	Password string  `json:"password" binding:"required,min=8,max=16"`
	Nik      *string `json:"nik" binding:"omitempty"`
	Phone    string  `json:"phone" binding:"required,e164"`
}