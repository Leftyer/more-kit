/** sys_dict.go 扁平键值字典仓储（按 dicType 查 key/value） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** SysDict 表实体：单条字典项，按 dicType 分桶的键值对 by:Leftyer dt:2024-08-06 */
type SysDict struct {
	kitutility.BaseEntity
	Dickey    string `db:"dickey" json:"dickey"`
	DicVal    string `db:"dicval" json:"dicVal"`
	DicType   int    `db:"dictype" json:"dicType"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** SysDictDto 查询模型：批量取键的 IN 集合与模糊匹配字段 by:Leftyer dt:2024-08-06 */
type SysDictDto struct {
	SysDict
	DickeyIn   []string `db:"-" json:"dickeyIn,omitempty"`
	DickeyLike string   `db:"-" json:"dickeyLike,omitempty"`
	DicValLike string   `db:"-" json:"dicValLike,omitempty"`
}

/** SysDictQuery 查询包装，形式与 SysAction/SysCategory 一致 过滤字段用 omitempty 影子声明，绑定层生成为可选参数；零值仍表示不过滤 by:Leftyer dt:2024-08-06 */
type SysDictQuery struct {
	SysDictDto
	kitutility.QueryAuditShadow
	Dickey    string `db:"-" json:"dickey,omitempty"`
	DicVal    string `db:"-" json:"dicVal,omitempty"`
	DicType   int    `db:"-" json:"dicType,omitempty"`
	SortOrder int    `db:"-" json:"sortOrder,omitempty"`
}

/** ISysDictRepo 扁平字典仓储接口 by:Leftyer dt:2024-08-06 */
type ISysDictRepo interface {
	IBaseRepository[SysDict, SysDictDto]
}

/** sysDictRepo 字典仓储实现 by:Leftyer dt:2024-08-06 */
type sysDictRepo struct {
	*BaseRepository[SysDict, SysDictDto]
}

/** SysDictRepo 构造字典仓储 by:Leftyer dt:2024-08-06 */
func SysDictRepo(db kitdb.DBer) ISysDictRepo {
	base := BaseRepo[SysDict](db, `sys_dict`, buildSysDictWhere)
	return &sysDictRepo{BaseRepository: base}
}

/** buildSysDictWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildSysDictWhere(dto SysDictDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`dickey`, dto.Dickey).In(`dickey`, dto.DickeyIn)
	w.Group(func(g *Where) { g.OrLike(`dickey`, dto.DickeyLike).OrLike(`dicval`, dto.DicValLike) })
	w.Int(`dictype`, dto.DicType)
	return w.args, nil
}
