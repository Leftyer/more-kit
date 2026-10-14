/* kitRepositorySysOrg.go 组织仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysOrg struct {
	kitUtility.BaseEntity
	OrgCode   string `db:"orgcode" json:"orgCode"`
	OrgName   string `db:"orgname" json:"orgName"`
	OrgLevel  int    `db:"orglevel" json:"orgLevel"`
	ParentId  string `db:"parentid" json:"parentId"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** Dto模型 */
type SysOrgDto struct {
	SysOrg
	OrgCodeIn   []string `db:"-" json:"orgCodeIn,omitempty"`
	OrgCodeLike string   `db:"-" json:"orgCodeLike,omitempty"`
	OrgNameLike string   `db:"-" json:"orgNameLike,omitempty"`
	ParentIdIn  []string `db:"-" json:"parentIdIn,omitempty"`
}

/** Query模型 */
type SysOrgQuery struct {
	SysOrgDto
}

/** 组织仓储接口 */
type ISysOrgRepo interface {
	IBaseRepository[SysOrg, SysOrgDto]
}

/** 仓储实现结构体 */
type sysOrgRepo struct {
	*BaseRepository[SysOrg, SysOrgDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysOrgRepo(db kitDB.DBer) ISysOrgRepo {
	base := BaseRepo[SysOrg](db, "sys_org", buildSysOrgWhere)
	return &sysOrgRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysOrgWhere(dto SysOrgDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.OrgCode != "" {
		params = append(params, dto.OrgCode)
		sb.WriteString(` AND t.orgcode = `)
		sb.WriteString(next())
	}
	if len(dto.OrgCodeIn) > 0 {
		placeholders := make([]string, 0, len(dto.OrgCodeIn))
		for _, c := range dto.OrgCodeIn {
			params = append(params, c)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.orgcode IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.ParentId != "" || dto.ParentId == "0" {
		par := dto.ParentId
		if par == "0" {
			par = ""
		}
		params = append(params, par)
		sb.WriteString(` AND t.parentid = `)
		sb.WriteString(next())
	}
	if len(dto.ParentIdIn) > 0 {
		placeholders := make([]string, 0, len(dto.ParentIdIn))
		for _, p := range dto.ParentIdIn {
			params = append(params, p)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.parentid IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.OrgLevel > 0 {
		params = append(params, dto.OrgLevel)
		sb.WriteString(` AND t.orglevel = `)
		sb.WriteString(next())
	}
	if dto.OrgCodeLike != "" || dto.OrgNameLike != "" {
		sb.WriteString(` AND (1=0`)
	}
	if dto.OrgCodeLike != "" {
		params = append(params, "%"+dto.OrgCodeLike+"%")
		sb.WriteString(` OR t.orgcode LIKE `)
		sb.WriteString(next())
	}
	if dto.OrgNameLike != "" {
		params = append(params, "%"+dto.OrgNameLike+"%")
		sb.WriteString(` OR t.orgname LIKE `)
		sb.WriteString(next())
	}
	if dto.OrgCodeLike != "" || dto.OrgNameLike != "" {
		sb.WriteString(` )`)
	}

	return params, nil
}
