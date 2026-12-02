package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

type AdminPermission struct{}

func NewAdminPermission() *AdminPermission {
	return &AdminPermission{}
}

func (h *AdminPermission) Tree(c *gin.Context) {
	tree, err := services.PermissionTree()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, tree)
}

func (h *AdminPermission) Flat(c *gin.Context) {
	list, err := services.PermissionFlat()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminPermission) All(c *gin.Context) {
	list, err := services.AdminPermissionAll()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminPermission) List(c *gin.Context) {
	var req services.AdminPermissionListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := services.AdminPermissionList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

func (h *AdminPermission) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	p, err := services.AdminPermissionGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, p)
}

func (h *AdminPermission) Create(c *gin.Context) {
	var req services.AdminPermissionSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminPermissionCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminPermission) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req services.AdminPermissionSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminPermissionUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminPermission) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := services.AdminPermissionDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
