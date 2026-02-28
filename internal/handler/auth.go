package handler

import (
	"game-lobby-server/internal/middleware"
	"game-lobby-server/internal/pkg"
	"game-lobby-server/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Svc *service.AuthService
}

type sendOTPReq struct {
	Target string `json:"target" binding:"required"`
	Type   int    `json:"type" binding:"required,oneof=1 2"`
}

type loginReq struct {
	Target string `json:"target" binding:"required"`
	Type   int    `json:"type" binding:"required,oneof=1 2"`
	Code   string `json:"code" binding:"required,len=6"`
}

type googleLoginReq struct {
	IDToken string `json:"id_token" binding:"required"`
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) SendOTP(c *gin.Context) {
	var req sendOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	if err := h.Svc.SendOTP(req.Target, req.Type); err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.SuccessWithMsg(c, gin.H{"expire_seconds": 300}, "验证码已发送")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	result, err := h.Svc.Login(req.Target, req.Type, req.Code)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.Success(c, result)
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req googleLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	result, err := h.Svc.GoogleLogin(req.IDToken)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.Success(c, result)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		pkg.FailWithErr(c, pkg.ErrParam)
		return
	}

	accessToken, err := h.Svc.RefreshToken(req.RefreshToken)
	if err != nil {
		if appErr, ok := err.(*pkg.AppError); ok {
			pkg.FailWithErr(c, appErr)
			return
		}
		pkg.FailWithErr(c, pkg.ErrInternal)
		return
	}

	pkg.Success(c, gin.H{
		"access_token": accessToken,
		"expires_in":   86400,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token, _ := c.Get("token")
	h.Svc.Logout(token.(string))
	pkg.Success(c, nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := middleware.GetUserID(c)
	user, err := h.Svc.UserRepo.FindByID(userID)
	if err != nil {
		pkg.FailWithErr(c, pkg.ErrUserNotFound)
		return
	}
	pkg.Success(c, user)
}
