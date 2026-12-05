/* sys_action.go 操作权限位仓储 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysAction 表实体：权限动作码，按资源分组、按位权组合 by:Leftyer dt:2024-08-06 */
type SysAction struct {
	kitutility.BaseEntity
	ActCode      string `db:"actcode" json:"actCode"`
	ActName      string `db:"actname" json:"actName"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	BitFlag      int64  `db:"bitflag" json:"bitFlag"`
	GroupType    int    `db:"grouptype" json:"groupType"`
	SortOrder    int    `db:"sortorder" json:"sortOrder"`
}

/* SysActionDto 查询模型：过滤条件、动作码/动作名 IN 集合与模糊匹配字段 by:Leftyer dt:2024-08-06 */
type SysActionDto struct {
	SysAction
	ActNameIn   []string `db:"-" json:"actNameIn,omitempty"`
	ActCodeIn   []string `db:"-" json:"actCodeIn,omitempty"`
	ActCodeLike string   `db:"-" json:"actCodeLike,omitempty"`
	ActNameLike string   `db:"-" json:"actNameLike,omitempty"`
}

/*
 * SysActionQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数
 * 零值仍表示不过滤 by:Leftyer dt:2024-08-06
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

/* ISysActionRepo 权限动作仓储接口 by:Leftyer dt:2024-08-06 */
type ISysActionRepo interface {
	IBaseRepository[SysAction, SysActionDto]
}

/* sysActionRepo 权限动作仓储实现 by:Leftyer dt:2024-08-06 */
type sysActionRepo struct {
	*BaseRepository[SysAction, SysActionDto]
}

/* SysActionRepo 构造权限动作仓储 by:Leftyer dt:2024-08-06 */
func SysActionRepo(db kitdb.DBer) ISysActionRepo {
	base := BaseRepo[SysAction](db, `sys_action`, buildSysActionWhere)
	return &sysActionRepo{BaseRepository: base}
}

/* buildSysActionWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildSysActionWhere(dto SysActionDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str(`actname`, dto.ActName).Str(`actcode`, dto.ActCode)
	w.In(`actcode`, dto.ActCodeIn).In(`actname`, dto.ActNameIn)
	w.Int(`resourcetype`, dto.ResourceType).Int(`grouptype`, dto.GroupType).Int64(`bitflag`, dto.BitFlag)
	/* 模糊检索组 (1=0 OR ...) 避免空谓词 by:Leftyer dt:2024-08-06 */
	w.Group(func(g *Where) { g.OrLike(`actcode`, dto.ActCodeLike).OrLike(`actname`, dto.ActNameLike) })
	return w.args, nil
}
