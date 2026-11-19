/* kitRepositorySysOrg.go Organization Hierarchy Repository (adjacency-list tree, root = parentid empty/"0")
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: org node in the hierarchy (orgcode is the stable business key) by:Leftyer dt:2026-10-14 */
type SysOrg struct {
	kitutility.BaseEntity
	OrgCode   string `db:"orgcode" json:"orgCode"`
	OrgName   string `db:"orgname" json:"orgName"`
	OrgLevel  int    `db:"orglevel" json:"orgLevel"`
	ParentId  string `db:"parentid" json:"parentId"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** DTO: IN-lists for orgcode/parentid batch fetch + fuzzy payloads by:Leftyer dt:2026-10-14 */
type SysOrgDto struct {
	SysOrg
	OrgCodeIn   []string `db:"-" json:"orgCodeIn,omitempty"`
	OrgCodeLike string   `db:"-" json:"orgCodeLike,omitempty"`
	OrgNameLike string   `db:"-" json:"orgNameLike,omitempty"`
	ParentIdIn  []string `db:"-" json:"parentIdIn,omitempty"`
}

/*
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; zero value still
 * means no filter by:Leftyer dt:2026-11-19
 */
type SysOrgQuery struct {
	SysOrgDto
	kitutility.QueryAuditShadow
	OrgCode   string `db:"-" json:"orgCode,omitempty"`
	OrgName   string `db:"-" json:"orgName,omitempty"`
	OrgLevel  int    `db:"-" json:"orgLevel,omitempty"`
	ParentId  string `db:"-" json:"parentId,omitempty"`
	SortOrder int    `db:"-" json:"sortOrder,omitempty"`
}

/** ISysOrgRepo: org-hierarchy repository contract by:Leftyer dt:2026-10-14 */
type ISysOrgRepo interface {
	IBaseRepository[SysOrg, SysOrgDto]
}

/** sysOrgRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysOrgRepo struct {
	*BaseRepository[SysOrg, SysOrgDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysOrg repository by:Leftyer dt:2026-10-14 */
func SysOrgRepo(db kitdb.DBer) ISysOrgRepo {
	base := BaseRepo[SysOrg](db, "sys_org", buildSysOrgWhere)
	return &sysOrgRepo{BaseRepository: base, db: db}
}

/** buildSysOrgWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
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
	/* Root-node handling: legacy sentinel "0" means top-level (parentid=''); rewritten to empty string before
	   bind by:Leftyer dt:2026-10-14 */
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
	/* OR-group fuzzy: (1=0 OR orgcode LIKE .. OR orgname LIKE ..); same pattern as SysAction/SysCategory/SysDict
	   by:Leftyer dt:2026-10-14 */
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
