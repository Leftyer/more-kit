/* kitRepositorySysCategory.go Category Dictionary Repository (adjacency-list tree under sys_category)
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: single category node in the parentid adjacency tree by:Leftyer dt:2026-10-14 */
type SysCategory struct {
	kitutility.BaseEntity
	Title          string `db:"title" json:"title"`
	Icon           string `db:"icon" json:"icon"`
	Tag            string `db:"tag" json:"tag"`
	CategoryType   int    `db:"categorytype" json:"categoryType"`
	CategoryStatus int    `db:"categorystatus" json:"categoryStatus"`
	SortOrder      int    `db:"sortorder" json:"sortOrder"`
	ParentId       string `db:"parentid" json:"parentId"`
}

/** DTO: fuzzy-search payloads and IN-list filters for categorytype by:Leftyer dt:2026-10-14 */
type SysCategoryDto struct {
	SysCategory
	TitleLike      string `db:"-" json:"titleLike,omitempty"`
	TagLike        string `db:"-" json:"tagLike,omitempty"`
	CategoryTypeIn []int  `db:"-" json:"categoryTypeIn,omitempty"`
}

/*
  - Query wrapper: carries RBAC visibility hints (Roles/OrgId); NOT yet applied in buildSysCategoryWhere.
    Filter fields are shadowed with omitempty so bindings emit them optional; zero value still means no filter.
    by:Leftyer dt:2026-11-19
*/
type SysCategoryQuery struct {
	SysCategoryDto
	kitutility.QueryAuditShadow
	Title          string   `db:"-" json:"title,omitempty"`
	Icon           string   `db:"-" json:"icon,omitempty"`
	Tag            string   `db:"-" json:"tag,omitempty"`
	ParentId       string   `db:"-" json:"parentId,omitempty"`
	CategoryType   int      `db:"-" json:"categoryType,omitempty"`
	CategoryStatus int      `db:"-" json:"categoryStatus,omitempty"`
	SortOrder      int      `db:"-" json:"sortOrder,omitempty"`
	Roles          []string `db:"-" json:"roles,omitempty"`
	OrgId          string   `db:"-" json:"orgId,omitempty"`
}

/** ISysCategoryRepo: category dictionary repository contract by:Leftyer dt:2026-10-14 */
type ISysCategoryRepo interface {
	IBaseRepository[SysCategory, SysCategoryDto]
}

/** sysCategoryRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysCategoryRepo struct {
	*BaseRepository[SysCategory, SysCategoryDto]
}

/** Constructor: instantiate a typed SysCategory repository by:Leftyer dt:2026-10-14 */
func SysCategoryRepo(db kitdb.DBer) ISysCategoryRepo {
	base := BaseRepo[SysCategory](db, "sys_category", buildSysCategoryWhere)
	return &sysCategoryRepo{BaseRepository: base}
}

/** buildSysCategoryWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
func buildSysCategoryWhere(dto SysCategoryDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Ints("categorytype", dto.CategoryTypeIn)
	w.Str("parentid", dto.ParentId).Str("tag", dto.Tag)
	/* 模糊检索组 (1=0 OR title LIKE .. OR tag LIKE ..) by:Leftyer dt:2026-10-14 */
	w.Group(func(g *Where) { g.OrLike("title", dto.TitleLike).OrLike("tag", dto.TagLike) })
	w.Int("categorytype", dto.CategoryType).Int("categorystatus", dto.CategoryStatus)
	return w.args, nil
}
