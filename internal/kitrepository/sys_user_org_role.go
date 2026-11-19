/* kitRepositorySysUserOrgRole.go Triadic Assignment Repository (user × org × role) + cross-repo EnrichInfo
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"context"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity: one membership row binding exactly one user to one org with one role by:Leftyer dt:2026-10-14 */
type SysUserOrgRole struct {
	kitutility.BaseEntity
	UserId string `db:"userid" json:"userId"`
	OrgId  string `db:"orgid" json:"orgId"`
	RoleId string `db:"roleid" json:"roleId"`
}

/*
  - DTO: 3-way IN-lists + hydrated view-models. UserInfo/RoleInfo/OrgInfo populated ONLY by EnrichInfo (not
    SQL) by:Leftyer dt:2026-10-14
*/
type SysUserOrgRoleDto struct {
	SysUserOrgRole
	UserIdIn []string   `db:"-" json:"userIdIn,omitempty"`
	OrgIdIn  []string   `db:"-" json:"orgIdIn,omitempty"`
	RoleIdIn []string   `db:"-" json:"roleIdIn,omitempty"`
	UserInfo SysUserDto `db:"-" json:"userInfo"`
	RoleInfo SysRoleDto `db:"-" json:"roleInfo"`
	OrgInfo  SysOrgDto  `db:"-" json:"orgInfo"`
}

/*
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; hydrated view structs
 * shadowed as pointers (json omitempty has no effect on struct values) — they are hydrate-only, never WHERE
 * terms by:Leftyer dt:2026-11-19
 */
type SysUserOrgRoleQuery struct {
	SysUserOrgRoleDto
	kitutility.QueryAuditShadow
	UserId   string      `db:"-" json:"userId,omitempty"`
	OrgId    string      `db:"-" json:"orgId,omitempty"`
	RoleId   string      `db:"-" json:"roleId,omitempty"`
	UserInfo *SysUserDto `db:"-" json:"userInfo,omitempty"`
	RoleInfo *SysRoleDto `db:"-" json:"roleInfo,omitempty"`
	OrgInfo  *SysOrgDto  `db:"-" json:"orgInfo,omitempty"`
}

/** ISysUserOrgRoleRepo: triadic membership repository contract by:Leftyer dt:2026-10-14 */
type ISysUserOrgRoleRepo interface {
	IBaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
}

/** sysUserOrgRoleRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysUserOrgRoleRepo struct {
	*BaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysUserOrgRole repository by:Leftyer dt:2026-10-14 */
func SysUserOrgRoleRepo(db kitdb.DBer) ISysUserOrgRoleRepo {
	base := BaseRepo[SysUserOrgRole](db, "sys_user_org_role", buildSysUserOrgRoleWhere)
	return &sysUserOrgRoleRepo{BaseRepository: base, db: db}
}

/*
  - buildSysUserOrgRoleWhere: exact-match FK predicates only; NO (1=0) fuzzy (assignment rows are not
    text-searched) by:Leftyer dt:2026-10-14
*/
func buildSysUserOrgRoleWhere(dto SysUserOrgRoleDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.UserId != "" {
		params = append(params, dto.UserId)
		sb.WriteString(` AND t.userid = `)
		sb.WriteString(next())
	}
	if len(dto.UserIdIn) > 0 {
		placeholders := make([]string, 0, len(dto.UserIdIn))
		for _, u := range dto.UserIdIn {
			params = append(params, u)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.userid IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.OrgId != "" {
		params = append(params, dto.OrgId)
		sb.WriteString(` AND t.orgid = `)
		sb.WriteString(next())
	}
	if len(dto.OrgIdIn) > 0 {
		placeholders := make([]string, 0, len(dto.OrgIdIn))
		for _, o := range dto.OrgIdIn {
			params = append(params, o)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.orgid IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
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

	return params, nil
}

/* SysUserOrgRoleEnrichInfo: app-layer 3-way join.
 * 1) collect distinct ids via map (natural dedup, realization of enrichOperatorInfo draft)
 * 2) fan-out GetList to User/Org/Role repos
 * 3) back-fill DTO hydrate slots. NO SQL JOINs here.
 * Logger strings are business Chinese, left untouched per repo convention.
 * by:Leftyer dt:2026-10-14 */
func SysUserOrgRoleEnrichInfo(ctx context.Context, list []*SysUserOrgRoleDto) {
	if len(list) == 0 {
		return
	}

	um, om, rm := make(map[string]struct{}), make(map[string]struct{}), make(map[string]struct{})
	for _, v := range list {
		if v.UserId != "" {
			um[v.UserId] = struct{}{}
		}
		if v.OrgId != "" {
			om[v.OrgId] = struct{}{}
		}
		if v.RoleId != "" {
			rm[v.RoleId] = struct{}{}
		}
	}

	toSlice := func(m map[string]struct{}) []string {
		s := make([]string, 0, len(m))
		for k := range m {
			s = append(s, k)
		}
		return s
	}

	/* UserInfo */
	userMap := make(map[string]SysUserDto)
	if len(um) > 0 {
		if us, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: toSlice(um)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查用户失败: %v", err))
			return
		} else {
			for _, u := range us {
				userMap[u.Id] = kitmapper.MapperSingle[*SysUser, SysUserDto](u)
			}
		}
	}

	/* OrgInfo */
	orgMap := make(map[string]SysOrgDto)
	if len(om) > 0 {
		if os, err := SysOrgRepo(DBManager).GetList(ctx, SysOrgDto{IdIn: toSlice(om)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查组织失败: %v", err))
			return
		} else {
			for _, o := range os {
				orgMap[o.Id] = kitmapper.MapperSingle[*SysOrg, SysOrgDto](o)
			}
		}
	}

	/* RoleInfo */
	roleMap := make(map[string]SysRoleDto)
	if len(rm) > 0 {
		if rs, err := SysRoleRepo(DBManager).GetList(ctx, SysRoleDto{IdIn: toSlice(rm)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查角色失败: %v", err))
			return
		} else {
			for _, r := range rs {
				roleMap[r.Id] = kitmapper.MapperSingle[*SysRole, SysRoleDto](r)
			}
		}
	}

	for _, v := range list {
		if u, ok := userMap[v.UserId]; ok {
			v.UserInfo = u
		}
		if o, ok := orgMap[v.OrgId]; ok {
			v.OrgInfo = o
		}
		if r, ok := roleMap[v.RoleId]; ok {
			v.RoleInfo = r
		}
	}
}
