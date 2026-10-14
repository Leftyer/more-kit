/* kitRepositorySysCategory.go 分类仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 by:Leftyer */
type SysCategory struct {
	kitUtility.BaseEntity
	Title          string `db:"title" json:"title"`
	Icon           string `db:"icon" json:"icon"`
	Tag            string `db:"tag" json:"tag"`
	CategoryType   int    `db:"categorytype" json:"categoryType"`
	CategoryStatus int    `db:"categorystatus" json:"categoryStatus"`
	SortOrder      int    `db:"sortorder" json:"sortOrder"`
	ParentId       string `db:"parentid" json:"parentId"`
}

/** Dto模型 by:Leftyer */
type SysCategoryDto struct {
	SysCategory
	TitleLike      string `db:"-" json:"titleLike,omitempty"`
	TagLike        string `db:"-" json:"tagLike,omitempty"`
	CategoryTypeIn []int  `db:"-" json:"categoryTypeIn,omitempty"`
}

/** Query模型 by:Leftyer */
type SysCategoryQuery struct {
	SysCategoryDto
	Roles []string `db:"-" json:"roles,omitempty"`
	OrgId string   `db:"-" json:"orgId,omitempty"`
}

/** 分类仓储接口 by:Leftyer */
type ISysCategoryRepo interface {
	IBaseRepository[SysCategory, SysCategoryDto]
}

/** 仓储实现结构体 by:Leftyer */
type sysCategoryRepo struct {
	*BaseRepository[SysCategory, SysCategoryDto]
	db kitDB.DBer
}

/** 创建仓储实例 by:Leftyer */
func SysCategoryRepo(db kitDB.DBer) ISysCategoryRepo {
	base := BaseRepo[SysCategory](db, "sys_category", buildSysCategoryWhere)
	return &sysCategoryRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 by:Leftyer */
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
