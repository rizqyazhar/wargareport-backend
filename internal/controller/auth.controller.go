package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

type AuthController struct {
	as *service.AuthService
}

func NewAuthController(as *service.AuthService) *AuthController {
	return &AuthController{
		as: as,
	}
}

func (ac *AuthController) Register(c *gin.Context) {
	var registerReq dto.RegisterReq
	if err := c.ShouldBindJSON(&registerReq); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: apierror.InternalServerErrMsg,
		})
		return
	}
	if err := ac.as.CreateNewUser(c.Request.Context(), registerReq); err != nil {
		log.Println(err.Error())
		if errors.Is(err, apierror.ErrDuplicate) {
			c.JSON(http.StatusConflict, dto.Response{
				Msg: err.Error(),
			})
			return
		}
		if errors.Is(err, apierror.ErrFailedRegister) {
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: apierror.InternalServerErrMsg,
		})
		return
	}
	c.JSON(http.StatusCreated, dto.Response{
		Msg: "register success",
		Success: true,
	})
}