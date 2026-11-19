/* repository_SysRole.go RBAC Role Repository (root-role exclusion + code/name fuzzy search) by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: RBAC role node (rolecode is the stable business key, not Id) by:Leftyer dt:2026-10-14 */
type SysRole struct {
	kitutility.BaseEntity
	RoleCode  string `db:"rolecode" json:"roleCode"`
	RoleName  string `db:"rolename" json:"roleName"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** DTO: batch IN-lists, fuzzy payloads, and IgnoreRoot flag (drives super_admin exclusion) by:Leftyer dt:2026-10-14 */
type SysRoleDto struct {
	SysRole
	RoleCodeIn   []string `db:"-" json:"roleCodeIn,omitempty"`
	RoleCodeLike string   `db:"-" json:"roleCodeLike,omitempty"`
	RoleNameLike string   `db:"-" json:"roleNameLike,omitempty"`
	IgnoreRoot   bool     `db:"-"` /* not a db column, pure app-layer filter signal */
}

/*
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; IgnoreRoot keeps its
 * wire name (no tag on Dto layer) and false still means no root exclusion by:Leftyer dt:2026-11-19
 */
type SysRoleQuery struct {
	SysRoleDto
	kitutility.QueryAuditShadow
	RoleCode   string `db:"-" json:"roleCode,omitempty"`
	RoleName   string `db:"-" json:"roleName,omitempty"`
	SortOrder  int    `db:"-" json:"sortOrder,omitempty"`
	IgnoreRoot bool   `db:"-" json:"IgnoreRoot,omitempty"`
}

/** ISysRoleRepo: RBAC role repository contract by:Leftyer dt:2026-10-14 */
type ISysRoleRepo interface {
	IBaseRepository[SysRole, SysRoleDto]
}

/** sysRoleRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysRoleRepo struct {
	*BaseRepository[SysRole, SysRoleDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysRole repository by:Leftyer dt:2026-10-14 */
func SysRoleRepo(db kitdb.DBer) ISysRoleRepo {
	base := BaseRepo[SysRole](db, "sys_role", buildSysRoleWhere)
	return &sysRoleRepo{BaseRepository: base, db: db}
}

/** buildSysRoleWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
func buildSysRoleWhere(dto SysRoleDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }
	/* App-layer root-role exclusion: hard-coded 'super_admin' literal; evaluated BEFORE other rolecode
	   predicates by:Leftyer dt:2026-10-14 */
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
	/* OR-group fuzzy: (1=0 OR rolecode LIKE .. OR rolename LIKE ..); 5th reuse of the pattern by:Leftyer dt:2026-10-14 */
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

/* Hard-coded root-role UUID whitelist (mirrors IgnoreRoot in SQL, used by app-layer dropdowns) */
var IgnoreRootRoleIds = map[string]struct{}{
	"01a02a90-9a3e-749c-b5df-437c88e915e0": {},
	"01a02a91-0650-7ec5-bf02-42ef6b367ff4": {},
}

/* IgnoreRootsRole: O(1) membership check against the root-role whitelist by:Leftyer dt:2026-10-14 */
func IgnoreRootsRole(id string) bool {
	_, ok := IgnoreRootRoleIds[id]
	return ok
}
