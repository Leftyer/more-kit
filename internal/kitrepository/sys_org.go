/* kitRepositorySysOrg.go Organization Hierarchy Repository (adjacency-list tree, root = parentid empty/"0")
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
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
}

/** Constructor: instantiate a typed SysOrg repository by:Leftyer dt:2026-10-14 */
func SysOrgRepo(db kitdb.DBer) ISysOrgRepo {
	base := BaseRepo[SysOrg](db, "sys_org", buildSysOrgWhere)
	return &sysOrgRepo{BaseRepository: base}
}

/** buildSysOrgWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
func buildSysOrgWhere(dto SysOrgDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("orgcode", dto.OrgCode).In("orgcode", dto.OrgCodeIn)
	/* 历史哨兵 "0" 表示顶层节点，绑定空串 by:Leftyer dt:2026-10-14 */
	if dto.ParentId != "" {
		par := dto.ParentId
		if par == "0" {
			par = ""
		}
		w.Eq("parentid", par)
	}
	w.In("parentid", dto.ParentIdIn).Int("orglevel", dto.OrgLevel)
	w.Group(func(g *Where) { g.OrLike("orgcode", dto.OrgCodeLike).OrLike("orgname", dto.OrgNameLike) })
	return w.args, nil
}
