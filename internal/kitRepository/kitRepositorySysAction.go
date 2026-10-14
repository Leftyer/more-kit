/* kitRepositorySysAction.go 操作/权限位仓储 */

package kitRepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitDB"
	"gitee.com/Leftyer/more-kit/internal/kitUtility"
)

/** 表模型 */
type SysAction struct {
	kitUtility.BaseEntity
	ActCode      string `db:"actcode" json:"actCode"`
	ActName      string `db:"actname" json:"actName"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	BitFlag      int64  `db:"bitflag" json:"bitFlag"`
	GroupType    int    `db:"grouptype" json:"groupType"`
	SortOrder    int    `db:"sortorder" json:"sortOrder"`
}

/** Dto模型 */
type SysActionDto struct {
	SysAction
	ActNameIn   []string `db:"-" json:"actNameIn,omitempty"`
	ActCodeIn   []string `db:"-" json:"actCodeIn,omitempty"`
	ActCodeLike string   `db:"-" json:"actCodeLike,omitempty"`
	ActNameLike string   `db:"-" json:"actNameLike,omitempty"`
}

/** Query模型 */
type SysActionQuery struct {
	SysActionDto
}

/** 操作/权限位仓储接口 */
type ISysActionRepo interface {
	IBaseRepository[SysAction, SysActionDto]
}

/** 仓储实现结构体 */
type sysActionRepo struct {
	*BaseRepository[SysAction, SysActionDto]
	db kitDB.DBer
}

/** 创建仓储实例 */
func SysActionRepo(db kitDB.DBer) ISysActionRepo {
	base := BaseRepo[SysAction](db, "sys_action", buildSysActionWhere)
	return &sysActionRepo{BaseRepository: base, db: db}
}

/** 构建查询条件 */
func buildSysActionWhere(dto SysActionDto, sb *strings.Builder) ([]any, error) {
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	ph := len(params)
	next := func() string { ph++; return fmt.Sprintf("$%d", ph) }

	if dto.ActName != "" {
		params = append(params, dto.ActName)
		sb.WriteString(` AND t.actname = `)
		sb.WriteString(next())
	}
	if dto.ActCode != "" {
		params = append(params, dto.ActCode)
		sb.WriteString(` AND t.actcode = `)
		sb.WriteString(next())
	}

	if len(dto.ActCodeIn) > 0 {
		placeholders := make([]string, 0, len(dto.ActCodeIn))
		for _, c := range dto.ActCodeIn {
			params = append(params, c)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.actcode IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if len(dto.ActNameIn) > 0 {
		placeholders := make([]string, 0, len(dto.ActNameIn))
		for _, c := range dto.ActNameIn {
			params = append(params, c)
			placeholders = append(placeholders, next())
		}
		sb.WriteString(` AND t.actname IN (`)
		sb.WriteString(strings.Join(placeholders, ", "))
		sb.WriteString(`)`)
	}
	if dto.ResourceType > 0 {
		params = append(params, dto.ResourceType)
		sb.WriteString(` AND t.resourcetype = `)
		sb.WriteString(next())
	}
	if dto.GroupType > 0 {
		params = append(params, dto.GroupType)
		sb.WriteString(` AND t.grouptype = `)
		sb.WriteString(next())
	}
	if dto.BitFlag > 0 {
		params = append(params, dto.BitFlag)
		sb.WriteString(` AND t.bitflag = `)
		sb.WriteString(next())
	}
	if dto.ActCodeLike != "" || dto.ActNameLike != "" {
		sb.WriteString(` AND (1=0`)
	}
	if dto.ActCodeLike != "" {
		params = append(params, "%"+dto.ActCodeLike+"%")
		sb.WriteString(` OR t.actcode LIKE `)
		sb.WriteString(next())
	}
	if dto.ActNameLike != "" {
		params = append(params, "%"+dto.ActNameLike+"%")
		sb.WriteString(` OR t.actname LIKE `)
		sb.WriteString(next())
	}
	if dto.ActCodeLike != "" || dto.ActNameLike != "" {
		sb.WriteString(` )`)
	}

	return params, nil
}
