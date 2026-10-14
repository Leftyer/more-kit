/* kitRepositorySysDict.go 字典仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysDict struct {
	kitUtility.BaseEntity
	Dickey    string `db:"dickey" json:"dickey"`
	DicVal    string `db:"dicval" json:"dicVal"`
	DicType   int    `db:"dictype" json:"dicType"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** Dto模型 */
type SysDictDto struct {
	SysDict
	DickeyIn   []string `db:"-" json:"dickeyIn,omitempty"`
	DickeyLike string   `db:"-" json:"dickeyLike,omitempty"`
	DicValLike string   `db:"-" json:"dicValLike,omitempty"`
}

/** Query模型 */
type SysDictQuery struct {
	SysDictDto
}

/** 字典仓储接口 */
type ISysDictRepo interface {
	IBaseRepository[SysDict, SysDictDto]
}

/** 仓储实现结构体 */
type sysDictRepo struct {
	*BaseRepository[SysDict, SysDictDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysDictRepo(db kitDB.DBer) ISysDictRepo {
	base := BaseRepo[SysDict](db, "sys_dict", buildSysDictWhere)
	return &sysDictRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysDictWhere(dto SysDictDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.Dickey != "" {
		params = append(params, dto.Dickey)
		sb.WriteString(` AND t.dickey = `)
		sb.WriteString(next())
	}

	if len(dto.DickeyIn) > 0 {
		placeholders := make([]string, 0, len(dto.DickeyIn))
		for _, k := range dto.DickeyIn {
			params = append(params, k)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.dickey IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.DickeyLike != "" || dto.DicValLike != "" {
		sb.WriteString(` AND (1=0 `)
	}
	if dto.DickeyLike != "" {
		params = append(params, "%"+dto.DickeyLike+"%")
		sb.WriteString(` OR t.dickey LIKE `)
		sb.WriteString(next())
	}
	if dto.DicValLike != "" {
		params = append(params, "%"+dto.DicValLike+"%")
		sb.WriteString(` OR t.dicval LIKE `)
		sb.WriteString(next())
	}
	if dto.DickeyLike != "" || dto.DicValLike != "" {
		sb.WriteString(` ) `)
	}
	if dto.DicType > 0 {
		params = append(params, dto.DicType)
		sb.WriteString(` AND t.dictype = `)
		sb.WriteString(next())
	}

	return params, nil
}
