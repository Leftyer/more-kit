/* kitRepositorySysRolePermis.go 角色权限关联仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysRolePermis struct {
	kitUtility.BaseEntity
	RoleId       string `db:"roleid" json:"roleId"`
	MenuId       string `db:"menuid" json:"menuId"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	ActionId     string `db:"actionid" json:"actionId"`
	DataScope    int    `db:"datascope" json:"dataScope"`
	Extensions   string `db:"extensions" json:"extensions"`
}

/** Dto模型 */
type SysRolePermisDto struct {
	SysRolePermis
	RoleIdIn   []string `db:"-" json:"roleIdIn,omitempty"`
	ActionIdIn []string `db:"-" json:"actionIdIn,omitempty"`
}

/** Query模型 */
type SysRolePermisQuery struct {
	SysRolePermisDto
}

/** 角色权限关联仓储接口 */
type ISysRolePermisRepo interface {
	IBaseRepository[SysRolePermis, SysRolePermisDto]
}

/** 仓储实现结构体 */
type sysRolePermisRepo struct {
	*BaseRepository[SysRolePermis, SysRolePermisDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysRolePermisRepo(db kitDB.DBer) ISysRolePermisRepo {
	base := BaseRepo[SysRolePermis](db, "sys_role_permis", buildSysRolePermisWhere)
	return &sysRolePermisRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysRolePermisWhere(dto SysRolePermisDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.RoleId != "" {
		params = append(params, dto.RoleId)
		sb.WriteString(` AND t.roleid = `)
		sb.WriteString(next())
	}
	if len(dto.RoleIdIn) > 0 {
		placeholders := make([]string, 0, len(dto.RoleIdIn))
		for _, r := range dto.RoleIdIn {
			params = append(params, r)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.roleid IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.MenuId != "" {
		params = append(params, dto.MenuId)
		sb.WriteString(` AND t.menuid = `)
		sb.WriteString(next())
	}
	if dto.ResourceType > 0 {
		params = append(params, dto.ResourceType)
		sb.WriteString(` AND t.resourcetype = `)
		sb.WriteString(next())
	}
	if dto.ActionId != "" {
		params = append(params, dto.ActionId)
		sb.WriteString(` AND t.actionid = `)
		sb.WriteString(next())
	}
	if len(dto.ActionIdIn) > 0 {
		placeholders := make([]string, 0, len(dto.ActionIdIn))
		for _, a := range dto.ActionIdIn {
			params = append(params, a)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.actionid IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.DataScope > 0 {
		params = append(params, dto.DataScope)
		sb.WriteString(` AND t.datascope = `)
		sb.WriteString(next())
	}

	return params, nil
}
