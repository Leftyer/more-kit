/* kitRepositorySysAction.go Operation / Permission-Bit Repository by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model for a permission action code (bitmask + resource grouping) by:Leftyer dt:2026-10-14 */
type SysAction struct {
	kitutility.BaseEntity
	ActCode      string `db:"actcode" json:"actCode"`
	ActName      string `db:"actname" json:"actName"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	BitFlag      int64  `db:"bitflag" json:"bitFlag"`
	GroupType    int    `db:"grouptype" json:"groupType"`
	SortOrder    int    `db:"sortorder" json:"sortOrder"`
}

/** DTO: query filters, act-code/act-name IN sets and LIKE payloads by:Leftyer dt:2026-10-14 */
type SysActionDto struct {
	SysAction
	ActNameIn   []string `db:"-" json:"actNameIn,omitempty"`
	ActCodeIn   []string `db:"-" json:"actCodeIn,omitempty"`
	ActCodeLike string   `db:"-" json:"actCodeLike,omitempty"`
	ActNameLike string   `db:"-" json:"actNameLike,omitempty"`
}

/*
 * Query wrapper. Filter fields shadowed with omitempty so bindings emit them optional; zero value still
 * means no filter by:Leftyer dt:2026-11-19
 */
type SysActionQuery struct {
	SysActionDto
	kitutility.QueryAuditShadow
	ActCode      string `db:"-" json:"actCode,omitempty"`
	ActName      string `db:"-" json:"actName,omitempty"`
	ResourceType int    `db:"-" json:"resourceType,omitempty"`
	BitFlag      int64  `db:"-" json:"bitFlag,omitempty"`
	GroupType    int    `db:"-" json:"groupType,omitempty"`
	SortOrder    int    `db:"-" json:"sortOrder,omitempty"`
}

/** ISysActionRepo: permission-bit repository contract by:Leftyer dt:2026-10-14 */
type ISysActionRepo interface {
	IBaseRepository[SysAction, SysActionDto]
}

/** sysActionRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysActionRepo struct {
	*BaseRepository[SysAction, SysActionDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysAction repository by:Leftyer dt:2026-10-14 */
func SysActionRepo(db kitdb.DBer) ISysActionRepo {
	base := BaseRepo[SysAction](db, "sys_action", buildSysActionWhere)
	return &sysActionRepo{BaseRepository: base, db: db}
}

/** buildSysActionWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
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
	/* OR-group for fuzzy search: (1=0 OR actcode LIKE .. OR actname LIKE ..) avoids empty-predicate footgun
	   by:Leftyer dt:2026-10-14 */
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
