package services

import (
	"errors"

	"github.com/xing-zr/ginskiff/app/models"
	"github.com/xing-zr/ginskiff/internal/db"
	"gorm.io/gorm"
)

type AdminRoleListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Keyword  string `form:"keyword"`
}

type AdminRoleSaveReq struct {
	Name          string `json:"name" binding:"required,max=64"`
	Code          string `json:"code" binding:"required,max=64"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	PermissionIDs []uint `json:"permissionIds"`
	MenuIDs       []uint `json:"menuIds"`
}

func AdminRoleList(req AdminRoleListReq) (list []models.AdminRole, total int64, err error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}
	q := db.DB.Model(&models.AdminRole{}).Preload("Permissions").Preload("Menus")
	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("name LIKE ? OR code LIKE ?", kw, kw)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&list).Error
	return
}

func AdminRoleGet(id uint) (*models.AdminRole, error) {
	var r models.AdminRole
	if err := db.DB.Preload("Permissions").Preload("Menus").First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func AdminRoleCreate(req AdminRoleSaveReq) error {
	var n int64
	db.DB.Model(&models.AdminRole{}).Where("code = ?", req.Code).Count(&n)
	if n > 0 {
		return errors.New("角色编码已存在")
	}
	r := models.AdminRole{Name: req.Name, Code: req.Code, Remark: req.Remark, Status: req.Status}
	if r.Status == 0 {
		r.Status = 1
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
		if err := replaceRolePerms(tx, &r, req.PermissionIDs); err != nil {
			return err
		}
		if err := replaceRoleMenus(tx, &r, req.MenuIDs); err != nil {
			return err
		}
		InvalidateRolePermCache(r.ID)
		return nil
	})
}

func AdminRoleUpdate(id uint, req AdminRoleSaveReq) error {
	var r models.AdminRole
	if err := db.DB.First(&r, id).Error; err != nil {
		return err
	}
	var n int64
	db.DB.Model(&models.AdminRole{}).Where("code = ? AND id <> ?", req.Code, id).Count(&n)
	if n > 0 {
		return errors.New("角色编码已存在")
	}
	permIDs := req.PermissionIDs
	if r.Code == RoleCodeSuperAdmin {
		req.Code = RoleCodeSuperAdmin
		req.Status = 1
		var allPerms []models.AdminPermission
		if err := db.DB.Where("status = ?", 1).Find(&allPerms).Error; err != nil {
			return err
		}
		permIDs = make([]uint, len(allPerms))
		for i, p := range allPerms {
			permIDs[i] = p.ID
		}
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&r).Updates(map[string]interface{}{
			"name": req.Name, "code": req.Code, "remark": req.Remark, "status": req.Status,
		}).Error; err != nil {
			return err
		}
		if err := replaceRolePerms(tx, &r, permIDs); err != nil {
			return err
		}
		if err := replaceRoleMenus(tx, &r, req.MenuIDs); err != nil {
			return err
		}
		InvalidateRolePermCache(r.ID)
		return nil
	})
}

func replaceRolePerms(tx *gorm.DB, role *models.AdminRole, permIDs []uint) error {
	var perms []models.AdminPermission
	if len(permIDs) > 0 {
		if err := tx.Find(&perms, permIDs).Error; err != nil {
			return err
		}
	}
	return tx.Model(role).Association("Permissions").Replace(perms)
}

func replaceRoleMenus(tx *gorm.DB, role *models.AdminRole, menuIDs []uint) error {
	if role.Code == RoleCodeSuperAdmin {
		var all []models.AdminMenu
		if err := tx.Find(&all).Error; err != nil {
			return err
		}
		return tx.Model(role).Association("Menus").Replace(all)
	}
	var menus []models.AdminMenu
	if len(menuIDs) > 0 {
		if err := tx.Find(&menus, menuIDs).Error; err != nil {
			return err
		}
	}
	return tx.Model(role).Association("Menus").Replace(menus)
}

func AdminRoleDelete(id uint) error {
	var r models.AdminRole
	if err := db.DB.First(&r, id).Error; err != nil {
		return err
	}
	if r.Code == RoleCodeSuperAdmin {
		return errors.New("内置角色 super_admin 不可删除")
	}
	roleID := r.ID
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&r).Association("Permissions").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&r).Association("Menus").Clear(); err != nil {
			return err
		}
		if err := tx.Model(&r).Association("Users").Clear(); err != nil {
			return err
		}
		if err := tx.Delete(&r).Error; err != nil {
			return err
		}
		InvalidateRolePermCache(roleID)
		return nil
	})
}

func AdminRoleAll() ([]models.AdminRole, error) {
	var list []models.AdminRole
	err := db.DB.Where("status = ?", 1).Order("id ASC").Find(&list).Error
	return list, err
}
