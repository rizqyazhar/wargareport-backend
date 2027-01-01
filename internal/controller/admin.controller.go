package controller

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

type AdminController struct {
	ads *service.AdminService
}

func NewAdminController(ads *service.AdminService) *AdminController {
	return &AdminController{
		ads: ads,
	}
}

func (adc *AdminController) GetSlaBenchmark(c *gin.Context) {
	_, exist := c.Get("user_id")
	if !exist {
		c.JSON(http.StatusUnauthorized, dto.Response{
			Msg: "unauthorized",
			Success: false,
		})
		return
	}

	slas, err := adc.ads.GetSla(c.Request.Context())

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
		Data: slas,
	})
}
