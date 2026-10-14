/* kitRepositorySysUser.go 用户仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysUser struct {
	kitUtility.BaseEntity
	AccountNo   string `db:"accountno" json:"accountNo"`
	Phone       string `db:"phone" json:"phone"`
	AccountPwd  string `db:"accountpwd" json:"accountPwd,omitempty"`
	Avatar      string `db:"avatar" json:"avatar"`
	IsActive    int    `db:"isactive" json:"isActive"`
	AccountType int    `db:"accounttype" json:"accountType"`
	WkNo        string `db:"wkno" json:"wkNo"`
}

/** Dto模型 */
type SysUserDto struct {
	SysUser
	AccountLike string      `db:"-" json:"accountLike,omitempty"`
	PhoneLike   string      `db:"-" json:"phoneLike,omitempty"`
	WkNoLike    string      `db:"-" json:"wkNoLike,omitempty"`
	Roles       []string    `db:"-" json:"roles,omitempty"`
	RoleNames   []string    `db:"-" json:"roleNames,omitempty"`
	Orgs        []string    `db:"-" json:"orgs,omitempty"`
	OrgNames    []string    `db:"-" json:"orgNames,omitempty"`
	IgnoreRoot  bool        `db:"-" json:"-"`
	OrgList     []SysOrgDto `db:"-" json:"orgList"`
}

/** Query模型 */
type SysUserQuery struct {
	SysUserDto
	LastLoginTime string `db:"-" json:"lastLoginTime,omitempty"`
}

/** 用户仓储接口 */
type ISysUserRepo interface {
	IBaseRepository[SysUser, SysUserDto]
}

/** 仓储实现结构体 */
type sysUserRepo struct {
	*BaseRepository[SysUser, SysUserDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysUserRepo(db kitDB.DBer) ISysUserRepo {
	base := BaseRepo[SysUser](db, "sys_user", buildSysUserWhere)
	return &sysUserRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysUserWhere(dto SysUserDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }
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

/** 忽略用户 Id*/
var IgnoreRootUserIds = map[string]struct{}{
	"01a02a82-bab2-713d-9fa6-bdd7fff23b14": {},
	"01a02a83-2ca1-77b0-a8a8-f2c7d2cd03ba": {},
}

/** 忽略用户*/
func IgnoreRootsUser(id string) bool {
	_, ok := IgnoreRootUserIds[id]
	return ok
}

/** 清除用户密码 */
func CleanSysUserPwd(users ...*SysUser) {
	for _, u := range users {
		if u != nil {
			u.AccountPwd = ""
		}
	}
}
