package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

type AdminOpLog struct{}

func NewAdminOpLog() *AdminOpLog {
	return &AdminOpLog{}
}

func (h *AdminOpLog) List(c *gin.Context) {
	var req services.AdminOpLogListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := services.AdminOpLogList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}
