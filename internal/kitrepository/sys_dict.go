/* kitRepositorySysDict.go Flat KV Dictionary Repository (sys_dict: key/value lookup by dicType) by:Leftyer
   dt:2026-10-14 */

package kitrepository

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** Entity model: single dictionary entry (key/value pair under a dicType bucket) by:Leftyer dt:2026-10-14 */
type SysDict struct {
	kitutility.BaseEntity
	Dickey    string `db:"dickey" json:"dickey"`
	DicVal    string `db:"dicval" json:"dicVal"`
	DicType   int    `db:"dictype" json:"dicType"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** DTO: IN-list for batch key fetch and fuzzy-search payloads by:Leftyer dt:2026-10-14 */
type SysDictDto struct {
	SysDict
	DickeyIn   []string `db:"-" json:"dickeyIn,omitempty"`
	DickeyLike string   `db:"-" json:"dickeyLike,omitempty"`
	DicValLike string   `db:"-" json:"dicValLike,omitempty"`
}

/*
 * Query wrapper (mirrors SysAction/SysCategory shape). Filter fields shadowed with omitempty so bindings
 * emit them optional; zero value still means no filter by:Leftyer dt:2026-11-19
 */
type SysDictQuery struct {
	SysDictDto
	kitutility.QueryAuditShadow
	Dickey    string `db:"-" json:"dickey,omitempty"`
	DicVal    string `db:"-" json:"dicVal,omitempty"`
	DicType   int    `db:"-" json:"dicType,omitempty"`
	SortOrder int    `db:"-" json:"sortOrder,omitempty"`
}

/** ISysDictRepo: flat dictionary repository contract by:Leftyer dt:2026-10-14 */
type ISysDictRepo interface {
	IBaseRepository[SysDict, SysDictDto]
}

/** sysDictRepo: concrete implementation by:Leftyer dt:2026-10-14 */
type sysDictRepo struct {
	*BaseRepository[SysDict, SysDictDto]
	db kitdb.DBer
}

/** Constructor: instantiate a typed SysDict repository by:Leftyer dt:2026-10-14 */
func SysDictRepo(db kitdb.DBer) ISysDictRepo {
	base := BaseRepo[SysDict](db, "sys_dict", buildSysDictWhere)
	return &sysDictRepo{BaseRepository: base, db: db}
}

/** buildSysDictWhere: assemble WHERE clauses and positional params ($1,$2...) by:Leftyer dt:2026-10-14 */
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
	/* OR-group for fuzzy search: (1=0 OR dickey LIKE .. OR dicval LIKE ..); same pattern as
	   SysAction/SysCategory by:Leftyer dt:2026-10-14 */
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
