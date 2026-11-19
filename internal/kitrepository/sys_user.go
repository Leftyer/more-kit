/* kitRepositorySysUser.go Operator-Identity Repository (account/org/role carrier, pwd-sanitization
   entrypoint) by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity: persisted user row. AccountPwd is omitted in JSON; never log raw pwd by:Leftyer dt:2026-10-14 */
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

/*
  - DTO: hydrate carrier for Roles/Orgs (populated post-query, NOT in SQL). IgnoreRoot drives app-layer root
    exclusion by:Leftyer dt:2026-10-14
*/
type SysUserDto struct {
	SysUser
	AccountLike string      `db:"-" json:"accountLike,omitempty"`
	PhoneLike   string      `db:"-" json:"phoneLike,omitempty"`
	WkNoLike    string      `db:"-" json:"wkNoLike,omitempty"`
	Roles       []string    `db:"-" json:"roles,omitempty"`
	RoleNames   []string    `db:"-" json:"roleNames,omitempty"`
	Orgs        []string    `db:"-" json:"orgs,omitempty"`
	OrgNames    []string    `db:"-" json:"orgNames,omitempty"`
	IgnoreRoot  bool        `db:"-"` /* pure app-layer signal, mirrors SysRoleDto */
	OrgList     []SysOrgDto `db:"-" json:"orgList"`
}

/*
 * Query wrapper: LastLoginTime is a display-only field (NOT consumed in buildSysUserWhere yet).
 * Filter fields shadowed with omitempty so bindings emit them optional; OrgList/IgnoreRoot keep their wire
 * names, empty list / false still mean no filtering by:Leftyer dt:2026-11-19
 */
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

	LastLoginTime string `db:"-" json:"lastLoginTime,omitempty"`
}

/** ISysUserRepo: operator-identity repository contract by:Leftyer dt:2026-10-14 */
type ISysUserRepo interface {
	IBaseRepository[SysUser, SysUserDto]
}

/** sysUserRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysUserRepo struct {
	*BaseRepository[SysUser, SysUserDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysUser repository by:Leftyer dt:2026-10-14 */
func SysUserRepo(db kitdb.DBer) ISysUserRepo {
	base := BaseRepo[SysUser](db, "sys_user", buildSysUserWhere)
	return &sysUserRepo{BaseRepository: base, db: db}
}

/*
  - buildSysUserWhere: exact-match + 3-field fuzzy OR-group; IgnoreRoot excludes accounttype=1 (super-admin
    equivalent) by:Leftyer dt:2026-10-14
*/
func buildSysUserWhere(dto SysUserDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }
	/* Root-user exclusion: accounttype=1 is the user-layer twin of SysRole's 'super_admin' literal by:Leftyer
	   dt:2026-10-14 */
	if dto.IgnoreRoot {
		sb.WriteString(` AND t.accounttype <> 1 `)
	}

	if dto.AccountNo != "" {
		params = append(params, dto.AccountNo)
		sb.WriteString(` AND t.accountno = `)
		sb.WriteString(next())
	}
	if dto.Phone != "" {
		params = append(params, dto.Phone)
		sb.WriteString(` AND t.phone = `)
		sb.WriteString(next())
	}
	if dto.WkNo != "" {
		params = append(params, dto.WkNo)
		sb.WriteString(` AND t.wkno = `)
		sb.WriteString(next())
	}
	/* 3-field fuzzy OR (1=0): accountno | phone | wkno ; 6th reuse of the pattern, only 3-field variant in repo
	   layer by:Leftyer dt:2026-10-14 */
	if dto.AccountLike != "" || dto.PhoneLike != "" || dto.WkNoLike != "" {
		sb.WriteString(` AND (1=0 `)
	}
	if dto.AccountLike != "" {
		params = append(params, "%"+dto.AccountLike+"%")
		sb.WriteString(` OR t.accountno LIKE `)
		sb.WriteString(next())
	}
	if dto.PhoneLike != "" {
		params = append(params, "%"+dto.PhoneLike+"%")
		sb.WriteString(` OR t.phone LIKE `)
		sb.WriteString(next())
	}
	if dto.WkNoLike != "" {
		params = append(params, "%"+dto.WkNoLike+"%")
		sb.WriteString(` OR t.wkno LIKE `)
		sb.WriteString(next())
	}
	if dto.AccountLike != "" || dto.PhoneLike != "" || dto.WkNoLike != "" {
		sb.WriteString(` ) `)
	}
	if dto.IsActive > 0 {
		params = append(params, dto.IsActive)
		sb.WriteString(` AND t.isactive = `)
		sb.WriteString(next())
	}
	if dto.AccountType > 0 {
		params = append(params, dto.AccountType)
		sb.WriteString(` AND t.accounttype = `)
		sb.WriteString(next())
	}

	return params, nil
}

/* Hard-coded root-user UUID whitelist (app-layer twin of IgnoreRootRoleIds) by:Leftyer dt:2026-10-14 */
/** 忽略用户 Id*/
var IgnoreRootUserIds = map[string]struct{}{
	"01a02a82-bab2-713d-9fa6-bdd7fff23b14": {},
	"01a02a83-2ca1-77b0-a8a8-f2c7d2cd03ba": {},
}

/* IgnoreRootsUser: O(1) root-user membership check by:Leftyer dt:2026-10-14 */
/** 忽略用户*/
func IgnoreRootsUser(id string) bool {
	_, ok := IgnoreRootUserIds[id]
	return ok
}

/* CleanSysUserPwd: strip pwd before JSON/response; ONLY sanitization point in repo layer. Never persist this
   mutation! by:Leftyer dt:2026-10-14 */
/** 清除用户密码 */
func CleanSysUserPwd(users ...*SysUser) {
	for _, u := range users {
		if u != nil {
			u.AccountPwd = ""
		}
	}
}
