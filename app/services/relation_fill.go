package services

import (
	"github.com/xing-zr/ginskiff/app/models"
	"github.com/xing-zr/ginskiff/internal/db"
)

// fillUserDepts 按 dept_id 批量填充用户部门（无库外键）
func fillUserDepts(users []models.AdminUser) {
	ids := make([]uint, 0)
	seen := map[uint]struct{}{}
	for i := range users {
		if users[i].DeptID == nil || *users[i].DeptID == 0 {
			continue
		}
		id := *users[i].DeptID
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	var depts []models.AdminDept
	if err := db.DB.Where("id IN ?", ids).Find(&depts).Error; err != nil {
		return
	}
	byID := make(map[uint]models.AdminDept, len(depts))
	for _, d := range depts {
		byID[d.ID] = d
	}
	for i := range users {
		if users[i].DeptID == nil {
			continue
		}
		if d, ok := byID[*users[i].DeptID]; ok {
			cp := d
			users[i].Dept = &cp
		}
	}
}

func fillUserDept(u *models.AdminUser) {
	if u == nil || u.DeptID == nil || *u.DeptID == 0 {
		return
	}
	var d models.AdminDept
	if err := db.DB.First(&d, *u.DeptID).Error; err == nil {
		u.Dept = &d
	}
}

// fillMenuPermissions 按 permission_id 批量填充菜单权限（无库外键）
func fillMenuPermissions(menus []models.AdminMenu) {
	ids := make([]uint, 0)
	seen := map[uint]struct{}{}
	for i := range menus {
		if menus[i].PermissionID == nil || *menus[i].PermissionID == 0 {
			continue
		}
		id := *menus[i].PermissionID
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	var perms []models.AdminPermission
	if err := db.DB.Where("id IN ?", ids).Find(&perms).Error; err != nil {
		return
	}
	byID := make(map[uint]models.AdminPermission, len(perms))
	for _, p := range perms {
		byID[p.ID] = p
	}
	for i := range menus {
		if menus[i].PermissionID == nil {
			continue
		}
		if p, ok := byID[*menus[i].PermissionID]; ok {
			cp := p
			menus[i].Permission = &cp
		}
	}
}

func fillMenuPermission(m *models.AdminMenu) {
	if m == nil || m.PermissionID == nil || *m.PermissionID == 0 {
		return
	}
	var p models.AdminPermission
	if err := db.DB.First(&p, *m.PermissionID).Error; err == nil {
		m.Permission = &p
	}
}

// fillAPIPermissions 按 permission_id 批量填充接口权限（无库外键）
func fillAPIPermissions(apis []models.AdminAPI) {
	ids := make([]uint, 0)
	seen := map[uint]struct{}{}
	for i := range apis {
		if apis[i].PermissionID == 0 {
			continue
		}
		id := apis[i].PermissionID
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return
	}
	var perms []models.AdminPermission
	if err := db.DB.Where("id IN ?", ids).Find(&perms).Error; err != nil {
		return
	}
	byID := make(map[uint]models.AdminPermission, len(perms))
	for _, p := range perms {
		byID[p.ID] = p
	}
	for i := range apis {
		if p, ok := byID[apis[i].PermissionID]; ok {
			apis[i].Permission = p
		}
	}
}

func fillAPIPermission(row *models.AdminAPI) {
	if row == nil || row.PermissionID == 0 {
		return
	}
	var p models.AdminPermission
	if err := db.DB.First(&p, row.PermissionID).Error; err == nil {
		row.Permission = p
	}
}
