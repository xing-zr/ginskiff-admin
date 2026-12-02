package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/services"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

type AdminDept struct{}

func NewAdminDept() *AdminDept {
	return &AdminDept{}
}

func (h *AdminDept) Tree(c *gin.Context) {
	tree, err := services.AdminDeptTreeList()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, tree)
}

func (h *AdminDept) All(c *gin.Context) {
	list, err := services.AdminDeptAll()
	if err != nil {
		response.FailServer(c, err.Error())
		return
	}
	response.OK(c, list)
}

func (h *AdminDept) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	d, err := services.AdminDeptGet(uint(id))
	if err != nil {
		response.FailBadRequest(c, "记录不存在")
		return
	}
	response.OK(c, d)
}

func (h *AdminDept) Create(c *gin.Context) {
	var req services.AdminDeptSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminDeptCreate(req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminDept) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	var req services.AdminDeptSaveReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	if err := services.AdminDeptUpdate(uint(id), req); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}

func (h *AdminDept) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.FailBadRequest(c, "id 无效")
		return
	}
	if err := services.AdminDeptDelete(uint(id)); err != nil {
		response.FailBadRequest(c, err.Error())
		return
	}
	response.OK(c, nil)
}
