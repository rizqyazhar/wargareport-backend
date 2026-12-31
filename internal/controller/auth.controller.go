package controller

import (
	"errors"
	"log"
	"net/http"
	"strings"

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
        c.JSON(http.StatusBadRequest, dto.Response{
            Msg: err.Error(),
            Success: false,
        })
        return
    }

    if err := ac.as.CreateNewUser(c.Request.Context(),registerReq); err != nil {
		log.Println(err.Error())
			
		if errors.Is(err, apierror.ErrDuplicate) || errors.Is(err, apierror.ErrDuplicateNik) {
			c.JSON(http.StatusConflict, dto.Response{
                Msg:     err.Error(),
                Success: false,
    	    })
    	    return
		}

        c.JSON(http.StatusInternalServerError, dto.Response{
        Msg: apierror.InternalServerErrMsg,
        Success: false,
        })
        return
    }

    c.JSON(http.StatusCreated, dto.Response{
        Msg: "register success",
        Success: true,
    })
}

func (ac *AuthController) Login(c *gin.Context) {
    var loginReq dto.LoginReq

    if err := c.ShouldBindJSON(&loginReq); err != nil {
        c.JSON(http.StatusBadRequest, dto.Response{
            Msg:     err.Error(),
            Success: false,
        })
        return
    }

    result, err := ac.as.Login(
        c.Request.Context(),
        loginReq,
        c.ClientIP(),
        c.Request.UserAgent(),
    )

    if err != nil {
        log.Println(err.Error())

        if errors.Is(err, apierror.ErrInvalidCredentials) {
            c.JSON(http.StatusUnauthorized, dto.Response{
                Msg:     err.Error(),
                Success: false,
            })
            return
        }

        c.JSON(http.StatusInternalServerError, dto.Response{
            Msg:     apierror.InternalServerErrMsg,
            Success: false,
        })
        return
    }

    c.JSON(http.StatusOK, dto.Response{
        Msg:     "login success",
        Success: true,
        Data:    result,
    })
}

func (ac *AuthController) Logout(c *gin.Context) {

    // 1. Get user ID from middleware
    userId, exists := c.Get("user_id")

    if !exists {
        c.JSON(http.StatusUnauthorized, dto.Response{
            Msg:     "unauthorized",
            Success: false,
        })
        return
    }

    userIdStr, ok := userId.(string)

    if !ok {
        c.JSON(http.StatusUnauthorized, dto.Response{
            Msg:     "unauthorized",
            Success: false,
        })
        return
    }

    // 2. Get access token
    authHeader := c.GetHeader("Authorization")
    parts := strings.SplitN(authHeader, " ", 2)

    if len(parts) != 2 {
        c.JSON(http.StatusUnauthorized, dto.Response{
            Msg:     "invalid authorization format",
            Success: false,
        })
        return
    }

    accessToken := strings.TrimSpace(parts[1])

    // 3. Logout
    err := ac.as.Logout(
        c.Request.Context(),
        userIdStr,
        accessToken,
    )

    if err != nil {
        log.Println(err.Error())

        if errors.Is(err, apierror.ErrUnauthorized) {
            c.JSON(http.StatusUnauthorized, dto.Response{
                Msg:     err.Error(),
                Success: false,
            })
            return
        }

        c.JSON(http.StatusInternalServerError, dto.Response{
            Msg:     apierror.InternalServerErrMsg,
            Success: false,
        })
        return
    }

    // 4. Response
    c.JSON(http.StatusOK, dto.Response{
        Msg:     "logout success",
        Success: true,
    })
}