/* kitRepositorySysUserOrgRole.go 用户-组织-角色关联仓储 */

package kitRepository

import (
	"context"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitMapper"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysUserOrgRole struct {
	kitUtility.BaseEntity
	UserId string `db:"userid" json:"userId"`
	OrgId  string `db:"orgid" json:"orgId"`
	RoleId string `db:"roleid" json:"roleId"`
}

/** Dto模型 */
type SysUserOrgRoleDto struct {
	SysUserOrgRole
	UserIdIn []string   `db:"-" json:"userIdIn,omitempty"`
	OrgIdIn  []string   `db:"-" json:"orgIdIn,omitempty"`
	RoleIdIn []string   `db:"-" json:"roleIdIn,omitempty"`
	UserInfo SysUserDto `db:"-" json:"userInfo"`
	RoleInfo SysRoleDto `db:"-" json:"roleInfo"`
	OrgInfo  SysOrgDto  `db:"-" json:"orgInfo"`
}

/** Query模型 */
type SysUserOrgRoleQuery struct {
	SysUserOrgRoleDto
}

/** 用户-组织-角色关联仓储接口 */
type ISysUserOrgRoleRepo interface {
	IBaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
}

/** 仓储实现结构体 */
type sysUserOrgRoleRepo struct {
	*BaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysUserOrgRoleRepo(db kitDB.DBer) ISysUserOrgRoleRepo {
	base := BaseRepo[SysUserOrgRole](db, "sys_user_org_role", buildSysUserOrgRoleWhere)
	return &sysUserOrgRoleRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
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

/** 联表信息 */
func SysUserOrgRoleEnrichInfo(ctx context.Context, list []*SysUserOrgRoleDto) {
	if len(list) <= 0 {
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

	/* 用户信息 */
	userMap := make(map[string]SysUserDto)
	if len(um) > 0 {
		if us, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: toSlice(um)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查用户失败: %v", err))
			return
		} else {
			for _, u := range us {
				userMap[u.Id] = kitMapper.MapperSingle[*SysUser, SysUserDto](u)
			}
		}
	}

	/* 组织信息 */
	orgMap := make(map[string]SysOrgDto)
	if len(om) > 0 {
		if os, err := SysOrgRepo(DBManager).GetList(ctx, SysOrgDto{IdIn: toSlice(om)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查组织失败: %v", err))
			return
		} else {
			for _, o := range os {
				orgMap[o.Id] = kitMapper.MapperSingle[*SysOrg, SysOrgDto](o)
			}
		}
	}

	/* 角色信息 */
	roleMap := make(map[string]SysRoleDto)
	if len(rm) > 0 {
		if rs, err := SysRoleRepo(DBManager).GetList(ctx, SysRoleDto{IdIn: toSlice(rm)}); err != nil {
			Logger(fmt.Sprintf("[SysUserOrgRoleEnrichInfo] 查角色失败: %v", err))
			return
		} else {
			for _, r := range rs {
				roleMap[r.Id] = kitMapper.MapperSingle[*SysRole, SysRoleDto](r)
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
