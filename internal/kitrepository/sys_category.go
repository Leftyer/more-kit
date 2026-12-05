/* sys_category.go 分类字典仓储（sys_category 邻接表树） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysCategory 表实体：按 parentid 组织的邻接表分类节点 by:Leftyer dt:2024-08-06 */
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

/* SysCategoryDto 查询模型：模糊匹配字段、分类类型 IN 与父级 IN 批量过滤 by:Leftyer dt:2024-08-06 */
type SysCategoryDto struct {
	SysCategory
	TitleLike      string   `db:"-" json:"titleLike,omitempty"`
	TagLike        string   `db:"-" json:"tagLike,omitempty"`
	CategoryTypeIn []int    `db:"-" json:"categoryTypeIn,omitempty"`
	ParentIdIn     []string `db:"-" json:"parentIdIn,omitempty"`
}

/*
 * SysCategoryQuery 查询包装：带 RBAC 可见性提示（Roles/OrgId），尚未在 buildSysCategoryWhere 生效
 * 过滤字段用 omitempty 影子声明，绑定层生成为可选参数；零值仍表示不过滤
 * by:Leftyer dt:2024-08-06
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

/* ISysCategoryRepo 分类字典仓储接口 by:Leftyer dt:2024-08-06 */
type ISysCategoryRepo interface {
	IBaseRepository[SysCategory, SysCategoryDto]
}

/* sysCategoryRepo 分类字典仓储实现 by:Leftyer dt:2024-08-06 */
type sysCategoryRepo struct {
	*BaseRepository[SysCategory, SysCategoryDto]
}

/* SysCategoryRepo 构造分类字典仓储 by:Leftyer dt:2024-08-06 */
func SysCategoryRepo(db kitdb.DBer) ISysCategoryRepo {
	base := BaseRepo[SysCategory](db, `sys_category`, buildSysCategoryWhere)
	return &sysCategoryRepo{BaseRepository: base}
}

/* buildSysCategoryWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildSysCategoryWhere(dto SysCategoryDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Ints(`categorytype`, dto.CategoryTypeIn)
	w.Str(`parentid`, dto.ParentId).In(`parentid`, dto.ParentIdIn).Str(`tag`, dto.Tag)
	/* 模糊检索组 (1=0 OR title LIKE .. OR tag LIKE ..) by:Leftyer dt:2024-08-06 */
	w.Group(func(g *Where) { g.OrLike(`title`, dto.TitleLike).OrLike(`tag`, dto.TagLike) })
	w.Int(`categorytype`, dto.CategoryType).Int(`categorystatus`, dto.CategoryStatus)
	return w.args, nil
}
