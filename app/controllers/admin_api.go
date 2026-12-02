package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

type AdminAPI struct{}

func NewAdminAPI() *AdminAPI {
	return &AdminAPI{}
}

func (h *AdminAPI) List(c *gin.Context) {
	var req services.AdminAPIListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := services.AdminAPIList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

func (h *AdminAPI) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	row, err := services.AdminAPIGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, row)
}

func (h *AdminAPI) Create(c *gin.Context) {
	var req services.AdminAPISaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminAPICreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPI) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req services.AdminAPISaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminAPIUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPI) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := services.AdminAPIDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminAPI) Reload(c *gin.Context) {
	if err := services.AdminAPIReloadRoutes(); err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, nil)
}
