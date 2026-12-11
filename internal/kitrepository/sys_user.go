/** sys_user.go 操作员身份仓储（账号/组织/角色载体，改密入口） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysUser 表实体：落库用户行，AccountPwd 不进 JSON，严禁打印明文口令 by:Leftyer dt:2024-08-06 */
type SysUser struct {
	kitutility.BaseEntity
	AccountNo   string `db:"accountno" json:"accountNo"`
	Phone       string `db:"phone" json:"phone"`
	AccountPwd  string `db:"accountpwd" json:"accountPwd,omitempty"`
	Avatar      string `db:"avatar" json:"avatar"`
	IsActive    int    `db:"isactive" json:"isActive"`
	AccountType int    `db:"accounttype" json:"accountType"`
	WkNo        string `db:"wkno" json:"wkNo"`
}

/** SysUserDto 查询模型：承载补齐后的角色与组织（查询后填充，不进 SQL），IgnoreRoot 控制应用层排除根用户 by:Leftyer dt:2024-08-06 */
type SysUserDto struct {
	SysUser
	AccountLike string      `db:"-" json:"accountLike,omitempty"`
	PhoneLike   string      `db:"-" json:"phoneLike,omitempty"`
	WkNoLike    string      `db:"-" json:"wkNoLike,omitempty"`
	Roles       []string    `db:"-" json:"roles,omitempty"`
	RoleNames   []string    `db:"-" json:"roleNames,omitempty"`
	Orgs        []string    `db:"-" json:"orgs,omitempty"`
	OrgNames    []string    `db:"-" json:"orgNames,omitempty"`
	IgnoreRoot  bool        `db:"-"`                  /** 纯应用层信号，与 SysRoleDto 对应 */
	Protected   bool        `db:"-" json:"protected"` /** 保留账号标记：门面按 accounttype 与白名单算出，前端据此收起删除入口 */
	OrgList     []SysOrgDto `db:"-" json:"orgList"`
}

/** SysUserQuery 查询包装 by:Leftyer dt:2024-08-06 */
type SysUserQuery struct {
	SysUserDto
	kitutility.QueryAuditShadow
	AccountNo   string      `db:"-" json:"accountNo,omitempty"`
	Phone       string      `db:"-" json:"phone,omitempty"`
	Avatar      string      `db:"-" json:"avatar,omitempty"`
	WkNo        string      `db:"-" json:"wkNo,omitempty"`
	IsActive    int         `db:"-" json:"isActive,omitempty"`
	AccountType int         `db:"-" json:"accountType,omitempty"`
	IgnoreRoot  bool        `db:"-" json:"IgnoreRoot,omitempty"`
	OrgList     []SysOrgDto `db:"-" json:"orgList,omitempty"`
	Protected   bool        `db:"-" json:"protected,omitempty"` /** 影子声明：入参不携带该标记，仅在出参带上 */

	LastLoginTime string `db:"-" json:"lastLoginTime,omitempty"`
}

/** UserId 当前用户主键的唯一取法：本类型同时嵌入 QueryAuditShadow.Id（浅层影子字段）与 SysUser.BaseEntity.Id，登录快照经 Mapper 只填前者，此处统一兜底，权限与审计一律走本方法 by:Leftyer dt:2024-08-06 */
func (s *SysUserQuery) UserId() string {
	if s.QueryAuditShadow.Id != `` {
		return s.QueryAuditShadow.Id
	}
	return s.BaseEntity.Id
}

/** ISysUserRepo 操作人身份仓储接口 by:Leftyer dt:2024-08-06 */
type ISysUserRepo interface {
	IBaseRepository[SysUser, SysUserDto]
}

/** sysUserRepo 用户仓储实现 by:Leftyer dt:2024-08-06 */
type sysUserRepo struct {
	*BaseRepository[SysUser, SysUserDto]
}

/** SysUserRepo 构造用户仓储 by:Leftyer dt:2024-08-06 */
func SysUserRepo(db kitdb.DBer) ISysUserRepo {
	base := BaseRepo[SysUser](db, `sys_user`, buildSysUserWhere)
	return &sysUserRepo{BaseRepository: base}
}

/** buildSysUserWhere 精确匹配加三字段模糊 OR 组；IgnoreRoot 为真时排除 accounttype=1（超管） by:Leftyer dt:2024-08-06 */
func buildSysUserWhere(dto SysUserDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	if dto.IgnoreRoot {
		w.Raw(` AND t.accounttype <> 1 `)
	}
	w.Str(`accountno`, dto.AccountNo).Str(`phone`, dto.Phone).Str(`wkno`, dto.WkNo)
	w.Group(func(g *Where) {
		g.OrLike(`accountno`, dto.AccountLike).OrLike(`phone`, dto.PhoneLike).OrLike(`wkno`, dto.WkNoLike)
	})
	w.Int(`isactive`, dto.IsActive).Int(`accounttype`, dto.AccountType)
	return w.args, nil
}

/** IgnoreRootUserIds 根用户 UUID 白名单，仅作旧库兼容兜底；新库一律以 sys_user.accounttype=1 为准 by:Leftyer dt:2024-08-06 */
var IgnoreRootUserIds = map[string]struct{}{
	`01a02a82-bab2-713d-9fa6-bdd7fff23b14`: {},
	`01a02a83-2ca1-77b0-a8a8-f2c7d2cd03ba`: {},
}

/** IgnoreRootsUser 常量级白名单判断，不查库，可安全放进循环 单靠白名单在换机器或重建库后必然失效，调用方须同时按 accounttype 判定（见门面 isRootUser） by:Leftyer dt:2024-08-06 */
func IgnoreRootsUser(id string) bool {
	_, ok := IgnoreRootUserIds[id]
	return ok
}

/** CleanSysUserPwd 出接口前清空口令，是仓储层唯一的口令清理点；清理后的对象禁止回写落库 by:Leftyer dt:2024-08-06 */
func CleanSysUserPwd(users ...*SysUser) {
	for _, u := range users {
		if u != nil {
			u.AccountPwd = ``
		}
	}
}
