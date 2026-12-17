/** sys_role.go RBAC 角色仓储（排除根角色 + 编码/名称模糊查询） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** SysRole 表实体：RBAC 角色节点，稳定业务键是 rolecode 而非 Id by:Leftyer dt:2024-08-06 */
type SysRole struct {
	kitutility.BaseEntity
	RoleCode  string `db:"rolecode" json:"roleCode"`
	RoleName  string `db:"rolename" json:"roleName"`
	SortOrder int    `db:"sortorder" json:"sortOrder"`
}

/** SysRoleDto 查询模型：批量 IN 集合、模糊匹配字段与 IgnoreRoot 标记（控制是否排除超管角色） by:Leftyer dt:2024-08-06 */
type SysRoleDto struct {
	SysRole
	RoleCodeIn   []string `db:"-" json:"roleCodeIn,omitempty"`
	RoleCodeLike string   `db:"-" json:"roleCodeLike,omitempty"`
	RoleNameLike string   `db:"-" json:"roleNameLike,omitempty"`
	IgnoreRoot   bool     `db:"-"` /** 非库字段，纯应用层过滤信号 */
}

/** SysRoleQuery 查询包装：过滤字段用 omitempty 影子声明，绑定层生成为可选参数 IgnoreRoot 沿用 DTO 层字段名（不加标签），为 false 时不过滤根角色 by:Leftyer dt:2024-08-06 */
type SysRoleQuery struct {
	SysRoleDto
	kitutility.QueryAuditShadow
	RoleCode   string `db:"-" json:"roleCode,omitempty"`
	RoleName   string `db:"-" json:"roleName,omitempty"`
	SortOrder  int    `db:"-" json:"sortOrder,omitempty"`
	IgnoreRoot bool   `db:"-" json:"IgnoreRoot,omitempty"`
}

/** ISysRoleRepo RBAC 角色仓储接口 by:Leftyer dt:2024-08-06 */
type ISysRoleRepo interface {
	IBaseRepository[SysRole, SysRoleDto]
}

/** sysRoleRepo 角色仓储实现 by:Leftyer dt:2024-08-06 */
type sysRoleRepo struct {
	*BaseRepository[SysRole, SysRoleDto]
}

/** SysRoleRepo 构造角色仓储 by:Leftyer dt:2024-08-06 */
func SysRoleRepo(db kitdb.DBer) ISysRoleRepo {
	base := BaseRepo[SysRole](db, `sys_role`, buildSysRoleWhere)
	return &sysRoleRepo{BaseRepository: base}
}

/** buildSysRoleWhere 拼 WHERE 条件与占位参数（$1,$2...） by:Leftyer dt:2024-08-06 */
func buildSysRoleWhere(dto SysRoleDto, sb *strings.Builder) ([]any, error) {
	w := NewWhereFrom(sb, BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb))
	if dto.IgnoreRoot {
		w.Raw(` AND t.rolecode <> 'super_admin' `)
	}
	w.Str(`rolecode`, dto.RoleCode).In(`rolecode`, dto.RoleCodeIn)
	w.Group(func(g *Where) { g.OrLike(`rolecode`, dto.RoleCodeLike).OrLike(`rolename`, dto.RoleNameLike) })
	return w.args, nil
}

/** IgnoreRootRoleIds 根角色 UUID 白名单，与 SQL 里的 IgnoreRoot 对应，应用层下拉框使用 by:Leftyer dt:2024-08-06 */
var IgnoreRootRoleIds = map[string]struct{}{
	`01a02a90-9a3e-749c-b5df-437c88e915e0`: {},
	`01a02a91-0650-7ec5-bf02-42ef6b367ff4`: {},
}

/** IgnoreRootsRole 常量级判断是否为根角色 by:Leftyer dt:2024-08-06 */
func IgnoreRootsRole(id string) bool {
	_, ok := IgnoreRootRoleIds[id]
	return ok
}
