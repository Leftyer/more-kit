/* repository_SysRole.go 角色仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysRole struct {
	kitUtility.BaseEntity
	RoleCode  string `db:"rolecode" json:"roleCode"`
	RoleName  string `db:"rolename" json:"roleName"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** Dto模型 */
type SysRoleDto struct {
	SysRole
	RoleCodeIn   []string `db:"-" json:"roleCodeIn,omitempty"`
	RoleCodeLike string   `db:"-" json:"roleCodeLike,omitempty"`
	RoleNameLike string   `db:"-" json:"roleNameLike,omitempty"`
	IgnoreRoot   bool     `db:"-" json:"-"`
}

/** Query模型 */
type SysRoleQuery struct {
	SysRoleDto
}

/** 角色仓储接口 */
type ISysRoleRepo interface {
	IBaseRepository[SysRole, SysRoleDto]
}

/** 仓储实现结构体 */
type sysRoleRepo struct {
	*BaseRepository[SysRole, SysRoleDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysRoleRepo(db kitDB.DBer) ISysRoleRepo {
	base := BaseRepo[SysRole](db, "sys_role", buildSysRoleWhere)
	return &sysRoleRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysRoleWhere(dto SysRoleDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }
	if dto.IgnoreRoot {
		sb.WriteString(` AND t.rolecode <> 'super_admin' `)
	}

	if dto.RoleCode != "" {
		params = append(params, dto.RoleCode)
		sb.WriteString(` AND t.rolecode = `)
		sb.WriteString(next())
	}
	if len(dto.RoleCodeIn) > 0 {
		placeholders := make([]string, 0, len(dto.RoleCodeIn))
		for _, c := range dto.RoleCodeIn {
			params = append(params, c)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.rolecode IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.RoleCodeLike != "" || dto.RoleNameLike != "" {
		sb.WriteString(` AND (1=0`)
	}
	if dto.RoleCodeLike != "" {
		params = append(params, "%"+dto.RoleCodeLike+"%")
		sb.WriteString(` OR t.rolecode LIKE `)
		sb.WriteString(next())
	}
	if dto.RoleNameLike != "" {
		params = append(params, "%"+dto.RoleNameLike+"%")
		sb.WriteString(` OR t.rolename LIKE `)
		sb.WriteString(next())
	}
	if dto.RoleCodeLike != "" || dto.RoleNameLike != "" {
		sb.WriteString(` )`)
	}

	return params, nil
}

/** 忽略角色 Id*/
var IgnoreRootRoleIds = map[string]struct{}{
	"01a02a90-9a3e-749c-b5df-437c88e915e0": {},
	"01a02a91-0650-7ec5-bf02-42ef6b367ff4": {},
}

/** 忽略角色*/
func IgnoreRootsRole(id string) bool {
	_, ok := IgnoreRootRoleIds[id]
	return ok
}
