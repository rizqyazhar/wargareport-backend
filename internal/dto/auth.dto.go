package dto

type RegisterReq struct {
	Email    string  `json:"email" binding:"required,email"`
	Fullname string  `json:"fullname" binding:"required"`
	Password string  `json:"password" binding:"required,min=8,max=16"`
	Nik      *string `json:"nik" binding:"omitempty"`
	Phone    string  `json:"phone" binding:"required,e164"`
}

type LoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int       `json:"expires_in"`
	User        LoginUser `json:"user"`
}

type LoginUser struct {
	Id       string `json:"id"`
	Email    string `json:"email"`
	Fullname string `json:"fullname"`
	Role     string `json:"role"`
}
