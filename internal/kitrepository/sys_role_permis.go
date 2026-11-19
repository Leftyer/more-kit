/* kitRepositorySysRolePermis.go RBAC Assignment-Matrix Repository (role × menu × action × data-scope)
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/*
  - Entity: one grant row linking role -> menu -> action with data-scope and opaque Extensions by:Leftyer
    dt:2026-10-14
*/
type SysRolePermis struct {
	kitutility.BaseEntity
	RoleId       string `db:"roleid" json:"roleId"`
	MenuId       string `db:"menuid" json:"menuId"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	ActionId     string `db:"actionid" json:"actionId"`
	DataScope    int    `db:"datascope" json:"dataScope"`
	Extensions   string `db:"extensions" json:"extensions"` /* JSON opaque payload, not parsed at repo layer */
}

/** DTO: batch IN-lists for RoleId/ActionId; no fuzzy-search (matrix is exact-match only) by:Leftyer dt:2026-10-14 */
type SysRolePermisDto struct {
	SysRolePermis
	RoleIdIn   []string `db:"-" json:"roleIdIn,omitempty"`
	ActionIdIn []string `db:"-" json:"actionIdIn,omitempty"`
}

/*
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; zero value still
 * means no filter (matrix is exact-match only) by:Leftyer dt:2026-11-19
 */
type SysRolePermisQuery struct {
	SysRolePermisDto
	kitutility.QueryAuditShadow
	RoleId       string `db:"-" json:"roleId,omitempty"`
	MenuId       string `db:"-" json:"menuId,omitempty"`
	ResourceType int    `db:"-" json:"resourceType,omitempty"`
	ActionId     string `db:"-" json:"actionId,omitempty"`
	DataScope    int    `db:"-" json:"dataScope,omitempty"`
	Extensions   string `db:"-" json:"extensions,omitempty"`
}

/** ISysRolePermisRepo: assignment-matrix repository contract by:Leftyer dt:2026-10-14 */
type ISysRolePermisRepo interface {
	IBaseRepository[SysRolePermis, SysRolePermisDto]
}

/** sysRolePermisRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysRolePermisRepo struct {
	*BaseRepository[SysRolePermis, SysRolePermisDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysRolePermis repository by:Leftyer dt:2026-10-14 */
func SysRolePermisRepo(db kitdb.DBer) ISysRolePermisRepo {
	base := BaseRepo[SysRolePermis](db, "sys_role_permis", buildSysRolePermisWhere)
	return &sysRolePermisRepo{BaseRepository: base, db: db}
}

/*
  - buildSysRolePermisWhere: exact-match predicates only; NO (1=0) fuzzy group here (matrix rows are not
    text-searched) by:Leftyer dt:2026-10-14
*/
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
