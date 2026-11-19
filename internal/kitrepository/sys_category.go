/* kitRepositorySysCategory.go Category Dictionary Repository (adjacency-list tree under sys_category)
   by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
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
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysCategory repository by:Leftyer dt:2026-10-14 */
func SysCategoryRepo(db kitdb.DBer) ISysCategoryRepo {
	base := BaseRepo[SysCategory](db, "sys_category", buildSysCategoryWhere)
	return &sysCategoryRepo{BaseRepository: base, db: db}
}

/** buildSysCategoryWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
func buildSysCategoryWhere(dto SysCategoryDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if len(dto.CategoryTypeIn) > 0 {
		placeholders := make([]string, len(dto.CategoryTypeIn))
		for i := range dto.CategoryTypeIn {
			placeholders[i] = next()
			params = append(params, dto.CategoryTypeIn[i])
		}
		sb.WriteString(` AND t.categorytype IN (`)
		sb.WriteString(strings.Join(placeholders, `, `))
		sb.WriteString(`)`)
	}
	if dto.ParentId != "" {
		params = append(params, dto.ParentId)
		sb.WriteString(` AND t.parentid = `)
		sb.WriteString(next())
	}
	if dto.Tag != "" {
		params = append(params, dto.Tag)
		sb.WriteString(` AND t.tag = `)
		sb.WriteString(next())
	}
	/* OR-group for fuzzy search: (1=0 OR title LIKE .. OR tag LIKE ..); mirrors SysAction pattern by:Leftyer
	   dt:2026-10-14 */
	if dto.TitleLike != "" || dto.TagLike != "" {
		sb.WriteString(` AND (1=0 `)
	}
	if dto.TitleLike != "" {
		params = append(params, "%"+dto.TitleLike+"%")
		sb.WriteString(` OR t.title LIKE `)
		sb.WriteString(next())
	}
	if dto.TagLike != "" {
		params = append(params, "%"+dto.TagLike+"%")
		sb.WriteString(` OR t.tag LIKE `)
		sb.WriteString(next())
	}
	if dto.TitleLike != "" || dto.TagLike != "" {
		sb.WriteString(` ) `)
	}
	if dto.CategoryType > 0 {
		params = append(params, dto.CategoryType)
		sb.WriteString(` AND t.categorytype = `)
		sb.WriteString(next())
	}
	if dto.CategoryStatus > 0 {
		params = append(params, dto.CategoryStatus)
		sb.WriteString(` AND t.categorystatus = `)
		sb.WriteString(next())
	}

	return params, nil
}
