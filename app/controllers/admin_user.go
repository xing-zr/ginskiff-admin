package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

type AdminUser struct{}

func NewAdminUser() *AdminUser {
	return &AdminUser{}
}

func (h *AdminUser) List(c *gin.Context) {
	var req services.AdminUserListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	list, total, err := services.AdminUserList(req)
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total, "page": req.Page, "pageSize": req.PageSize})
}

func (h *AdminUser) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	u, err := services.AdminUserGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, u)
}

func (h *AdminUser) Create(c *gin.Context) {
	var req services.AdminUserCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminUserCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminUser) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req services.AdminUserUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminUserUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminUser) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := services.AdminUserDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
