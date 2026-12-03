/* sys_org.go 组织层级仓储（邻接表树，根节点 parentid 空或 "0"） by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysOrg 表实体：层级组织节点，orgcode 为稳定业务键 by:Leftyer dt:2026-10-14 */
type SysOrg struct {
	kitutility.BaseEntity
	OrgCode   string `db:"orgcode" json:"orgCode"`
	OrgName   string `db:"orgname" json:"orgName"`
	OrgLevel  int    `db:"orglevel" json:"orgLevel"`
	ParentId  string `db:"parentid" json:"parentId"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/* SysOrgDto 查询模型：按 orgcode/parentid 批量取的 IN 集合与模糊匹配字段 by:Leftyer dt:2026-10-14 */
type SysOrgDto struct {
	SysOrg
	OrgCodeIn   []string `db:"-" json:"orgCodeIn,omitempty"`
	OrgCodeLike string   `db:"-" json:"orgCodeLike,omitempty"`
	OrgNameLike string   `db:"-" json:"orgNameLike,omitempty"`
	ParentIdIn  []string `db:"-" json:"parentIdIn,omitempty"`
}

/*
 * SysOrgQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数
 * 零值仍表示不过滤 by:Leftyer dt:2026-11-19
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

/* ISysOrgRepo 组织层级仓储接口 by:Leftyer dt:2026-10-14 */
type ISysOrgRepo interface {
	IBaseRepository[SysOrg, SysOrgDto]
}

/* sysOrgRepo 组织层级仓储实现 by:Leftyer dt:2026-10-14 */
type sysOrgRepo struct {
	*BaseRepository[SysOrg, SysOrgDto]
}

/* SysOrgRepo 构造组织层级仓储 by:Leftyer dt:2026-10-14 */
func SysOrgRepo(db kitdb.DBer) ISysOrgRepo {
	base := BaseRepo[SysOrg](db, "sys_org", buildSysOrgWhere)
	return &sysOrgRepo{BaseRepository: base}
}

/* buildSysOrgWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2026-10-14 */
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
