/* sys_user_org_role.go 用户 × 组织 × 角色三元绑定仓储，含跨仓 EnrichInfo by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysUserOrgRole 表实体：一条绑定把单个用户、单个组织、单个角色绑在一起 by:Leftyer dt:2024-08-06 */
type SysUserOrgRole struct {
	kitutility.BaseEntity
	UserId string `db:"userid" json:"userId"`
	OrgId  string `db:"orgid" json:"orgId"`
	RoleId string `db:"roleid" json:"roleId"`
}

/*
 * SysUserOrgRoleDto 查询模型：三向 IN 集合加补齐用的视图对象，UserInfo/RoleInfo/OrgInfo 只由 EnrichInfo 填充
 * by:Leftyer dt:2024-08-06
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
 * SysUserOrgRoleQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数
 * 补齐用的视图结构影子成指针（json 的 omitempty 对结构体值无效），只做补齐，不参与 WHERE
 * by:Leftyer dt:2024-08-06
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

/* ISysUserOrgRoleRepo 三元绑定仓储接口 by:Leftyer dt:2024-08-06 */
type ISysUserOrgRoleRepo interface {
	IBaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
}

/* sysUserOrgRoleRepo 三元绑定仓储实现 by:Leftyer dt:2024-08-06 */
type sysUserOrgRoleRepo struct {
	*BaseRepository[SysUserOrgRole, SysUserOrgRoleDto]
}

/* SysUserOrgRoleRepo 构造三元绑定仓储 by:Leftyer dt:2024-08-06 */
func SysUserOrgRoleRepo(db kitdb.DBer) ISysUserOrgRoleRepo {
	base := BaseRepo[SysUserOrgRole](db, "sys_user_org_role", buildSysUserOrgRoleWhere)
	return &sysUserOrgRoleRepo{BaseRepository: base}
}

/*
 * buildSysUserOrgRoleWhere 只拼外键精确匹配条件，不加 (1=0) 模糊组，因为绑定行不参与文本搜索
 * by:Leftyer dt:2024-08-06
 */
func buildSysUserOrgRoleWhere(dto SysUserOrgRoleDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("userid", dto.UserId).In("userid", dto.UserIdIn)
	w.Str("orgid", dto.OrgId).In("orgid", dto.OrgIdIn)
	w.Str("roleid", dto.RoleId).In("roleid", dto.RoleIdIn)
	return w.args, nil
}

/* SysUserOrgRoleEnrichInfo 应用层三向补齐
 * 1) 用 map 收集去重后的 id，天然完成 enrichOperatorInfo 草稿的诉求
 * 2) 依次向用户、组织、角色仓储取列表（SQLite 单连接下并发只会互相排队，串行更省事）
 * 3) 回填 DTO 的补齐槽位，全程不走 SQL JOIN；某一维度查询失败只跳过该维度，不连累其它维度
 * by:Leftyer dt:2024-08-06 */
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

	/* 用户信息 */
	userMap := make(map[string]SysUserDto)
	if len(um) > 0 {
		if us, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{IdIn: toSlice(um)}); err != nil {
			Logger("[SysUserOrgRoleEnrichInfo] 查用户失败: %v", err)
		} else {
			for _, u := range us {
				userMap[u.Id] = kitmapper.MapperSingle[*SysUser, SysUserDto](u)
			}
		}
	}

	/* 组织信息 */
	orgMap := make(map[string]SysOrgDto)
	if len(om) > 0 {
		if os, err := SysOrgRepo(DBManager).GetList(ctx, SysOrgDto{IdIn: toSlice(om)}); err != nil {
			Logger("[SysUserOrgRoleEnrichInfo] 查组织失败: %v", err)
		} else {
			for _, o := range os {
				orgMap[o.Id] = kitmapper.MapperSingle[*SysOrg, SysOrgDto](o)
			}
		}
	}

	/* 角色信息 */
	roleMap := make(map[string]SysRoleDto)
	if len(rm) > 0 {
		if rs, err := SysRoleRepo(DBManager).GetList(ctx, SysRoleDto{IdIn: toSlice(rm)}); err != nil {
			Logger("[SysUserOrgRoleEnrichInfo] 查角色失败: %v", err)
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
