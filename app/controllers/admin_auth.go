package controllers

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/middlewares"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/utils/captcha"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
	"github.com/xing-zr/ginskiff/internal/jwtutil"
)

type AdminAuth struct{}

func NewAdminAuth() *AdminAuth {
	return &AdminAuth{}
}

// Captcha GET /api/auth/captcha 获取图形验证码（无需登录）
func (a *AdminAuth) Captcha(c *gin.Context) {
	id, b64s, err := captcha.Generate()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"captchaId": id, "imageBase64": b64s})
}

func (a *AdminAuth) Login(c *gin.Context) {
	var req services.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	out, err := services.Login(req, c.ClientIP(), c.GetHeader("User-Agent"))
	if err != nil {
		response.FailUnauthorized(c, err.Error())
		return
	}
	response.OK(c, out)
}

func (a *AdminAuth) Refresh(c *gin.Context) {
	var req services.RefreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	out, err := services.Refresh(req)
	if err != nil {
		response.FailUnauthorized(c, err.Error())
		return
	}
	response.OK(c, out)
}

func (a *AdminAuth) Logout(c *gin.Context) {
	var req services.LogoutReq
	_ = c.ShouldBindJSON(&req)

	jti := ""
	if v, ok := c.Get(middlewares.CtxJTIKey); ok {
		jti, _ = v.(string)
	}
	raw := bearerToken(c.GetHeader("Authorization"))
	var exp time.Time
	if raw != "" {
		if claims, err := jwtutil.Parse(raw); err == nil {
			exp = jwtutil.ClaimsExpiry(claims)
			if jti == "" {
				jti = claims.JTI
			}
		}
	}
	_ = services.Logout(raw, req.RefreshToken, jti, exp)
	response.OK(c, nil)
}

func bearerToken(h string) string {
	const p = "Bearer "
	if !strings.HasPrefix(h, p) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(h, p))
}

func (a *AdminAuth) ChangePassword(c *gin.Context) {
	uid, ok := c.Get(middlewares.CtxUserIDKey)
	if !ok {
		response.FailUnauthorized(c, "未登录")
		return
	}
	var req services.ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.ChangePassword(uid.(uint), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (a *AdminAuth) Profile(c *gin.Context) {
	uid, ok := c.Get(middlewares.CtxUserIDKey)
	if !ok {
		response.FailUnauthorized(c, "未登录")
		return
	}
	out, err := services.Profile(uid.(uint))
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, out)
}
