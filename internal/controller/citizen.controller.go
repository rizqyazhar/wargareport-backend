package controller

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

type CitizenController struct {
	cs *service.CitizenService
}

func NewCitizenController(cs *service.CitizenService) *CitizenController {
	return &CitizenController{
		cs: cs,
	}
}

func (cc *CitizenController) GetCitizenProfile(c *gin.Context) {
	userId, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Msg: "unauthorized",
			Success: false,
		})
		return
	}

	userIdToStr, ok := userId.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Msg: "invalid user identity",
			Success: false,
		})
		return
	}

	profile, err := cc.cs.GetCitizenProfile(c.Request.Context(), userIdToStr)
	if err != nil {
		log.Println(err.Error())

		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: apierror.InternalServerErrMsg,
			Success: false,
		})

		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg: "success",
		Success: true,
		Data: profile,
	})
}