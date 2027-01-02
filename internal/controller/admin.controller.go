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

func (adc *AdminController) CreateAgency(c *gin.Context) {
    var agencyReq dto.CreateAgencyReq

    if err := c.ShouldBindJSON(&agencyReq); err != nil {
        c.JSON(http.StatusBadRequest, dto.Response{
            Msg:     "invalid request body",
            Success: false,
        })
        return
    }

    err := adc.ads.CreateAgency(
        c.Request.Context(),
        agencyReq,
    )
    if err != nil {
        if errors.Is(err, apierror.ErrDuplicate) {
            c.JSON(http.StatusConflict, dto.Response{
                Msg:     "agency email already exists",
                Success: false,
            })
            return
        }

        log.Println(err.Error())
        c.JSON(http.StatusInternalServerError, dto.Response{
            Msg:     "internal server error",
            Success: false,
        })
        return
    }

    c.JSON(http.StatusCreated, dto.Response{
        Msg:     "agency created successfully",
        Success: true,
    })
}