/* sys_role_permis.go RBAC 授权矩阵仓储（角色 × 菜单 × 操作 × 数据范围） by:Leftyer dt:2026-10-14 */

package kitrepository

import (
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/*
 * SysRolePermis 表实体：一条授权，串起角色、菜单、动作，并带数据范围与不透明扩展字段
 * by:Leftyer dt:2026-10-14
 */
type SysRolePermis struct {
	kitutility.BaseEntity
	RoleId       string `db:"roleid" json:"roleId"`
	MenuId       string `db:"menuid" json:"menuId"`
	ResourceType int    `db:"resourcetype" json:"resourceType"`
	ActionId     string `db:"actionid" json:"actionId"`
	DataScope    int    `db:"datascope" json:"dataScope"`
	Extensions   string `db:"extensions" json:"extensions"` /* JSON 不透明负载，仓储层不解析 */
}

/* SysRolePermisDto 查询模型：按 RoleId/ActionId/MenuId 批量取；无模糊匹配，矩阵只做精确匹配 by:Leftyer dt:2026-12-03 */
type SysRolePermisDto struct {
	SysRolePermis
	RoleIdIn   []string `db:"-" json:"roleIdIn,omitempty"`
	ActionIdIn []string `db:"-" json:"actionIdIn,omitempty"`
	MenuIdIn   []string `db:"-" json:"menuIdIn,omitempty"`
}

/*
 * SysRolePermisQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数
 * 零值仍表示不过滤，矩阵只做精确匹配 by:Leftyer dt:2026-11-19
 */
type SysRolePermisQuery struct {
	SysRolePermisDto
	kitutility.QueryAuditShadow
	RoleId       string `db:"-" json:"roleId,omitempty"`
	MenuId       string `db:"-" json:"menuId,omitempty"`
	ResourceType int    `db:"-" json:"resourceType,omitempty"`
	ActionId     string `db:"-" json:"actionId,omitempty"`
	DataScope    int    `db:"-" json:"dataScope,omitempty"`
	Extensions   string `db:"-" json:"extensions,omitempty"`
}

/* ISysRolePermisRepo 授权矩阵仓储接口 by:Leftyer dt:2026-10-14 */
type ISysRolePermisRepo interface {
	IBaseRepository[SysRolePermis, SysRolePermisDto]
}

/* sysRolePermisRepo 授权矩阵仓储实现 by:Leftyer dt:2026-10-14 */
type sysRolePermisRepo struct {
	*BaseRepository[SysRolePermis, SysRolePermisDto]
}

/* SysRolePermisRepo 构造授权矩阵仓储 by:Leftyer dt:2026-10-14 */
func SysRolePermisRepo(db kitdb.DBer) ISysRolePermisRepo {
	base := BaseRepo[SysRolePermis](db, "sys_role_permis", buildSysRolePermisWhere)
	return &sysRolePermisRepo{BaseRepository: base}
}

/*
 * buildSysRolePermisWhere 只拼精确匹配条件，不加 (1=0) 模糊组，因为矩阵行不参与文本搜索
 * by:Leftyer dt:2026-10-14
 */
func buildSysRolePermisWhere(dto SysRolePermisDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	w.Str("roleid", dto.RoleId).In("roleid", dto.RoleIdIn).Str("menuid", dto.MenuId).In("menuid", dto.MenuIdIn)
	w.Int("resourcetype", dto.ResourceType).Str("actionid", dto.ActionId).In("actionid", dto.ActionIdIn)
	w.Int("datascope", dto.DataScope)
	return w.args, nil
}
