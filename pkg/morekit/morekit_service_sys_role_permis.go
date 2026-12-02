/* morekit_service_sys_role_permis.go 角色权限矩阵服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_role_permis.go : role-permis matrix ==========================
   by:Leftyer dt:2026-10-14 */

/* SysRolePermisService by:Leftyer dt:2026-10-14 */
type SysRolePermisService struct{}

/* ManSysRolePermisService : constructor by:Leftyer dt:2026-10-14 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/* GetSysRolePermisSingle by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisSingle(
	ctx context.Context, query kitrepository.SysRolePermisQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录",
	)
}

/* GetSysRolePermisList by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisList(
	ctx context.Context, query kitrepository.SysRolePermisQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录", "", "",
	)
}

/* GetSysRolePermisCount by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisCount(
	ctx context.Context, query kitrepository.SysRolePermisQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录",
	)
}

/* GetSysRolePermisPage by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisPage(
	ctx context.Context, query kitrepository.SysRolePermisQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, "角色权限记录",
	)
}

/* GetSysRolePermisByRole : aggregate per role, sort literal resourcetype,ctime by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysRolePermisDto{RoleId: roleId, SortField: `resourcetype,ctime`, SortType: orderAsc},
	)
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](list),
	}
}

/* AddSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) AddSysRolePermis(
	ctx context.Context, dto kitrepository.SysRolePermisDto,
) kitutility.APIResult {
	if dto.RoleId == "" {
		return fail("角色ID不能为空")
	}
	if dto.ActionId == "" && dto.MenuId == "" {
		return fail("操作ID与菜单ID至少填一项")
	}
	rp := kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](dto)
	if err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).Add(ctx, rp); err != nil {
		return fail("新增角色权限失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](rp),
	}
}

/* BatchAddSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) BatchAddSysRolePermis(
	ctx context.Context, dtos []kitrepository.SysRolePermisDto,
) kitutility.APIResult {
	if len(dtos) == 0 {
		return fail("权限数据不能为空")
	}
	entities := make([]*kitrepository.SysRolePermis, 0, len(dtos))
	for _, d := range dtos {
		if d.RoleId == "" {
			return fail("存在角色ID为空的记录")
		}
		entities = append(entities, kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](d))
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, e := range entities {
		if err := repo.Add(ctx, e); err != nil {
			return fail("批量新增失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "批量新增成功"}
}

/* EditSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) EditSysRolePermis(
	ctx context.Context, dto kitrepository.SysRolePermisDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("记录ID不能为空")
	}
	if _, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetSingle(
		ctx, kitrepository.SysRolePermisDto{Id: dto.Id},
	); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该记录")
		}
		return fail("查询失败：" + err.Error())
	}
	updateRp := kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](dto)
	if err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).Edit(ctx, updateRp); err != nil {
		return fail("编辑失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](updateRp),
	}
}

/* RemoveSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), id, "角色权限记录",
	)
}

/* ClearByRole : soft-delete all per role by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) ClearByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if roleId == "" {
		return fail("角色ID不能为空")
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysRolePermisDto{RoleId: roleId},
	)
	if err != nil {
		return fail("查询角色权限失败：" + err.Error())
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, rp := range list {
		if err := repo.Remove(ctx, rp.Id); err != nil {
			return fail("清除失败：" + err.Error())
		}
	}
	return kitutility.APIResult{Code: 1, Message: "清除成功"}
}

/* BatchRemoveSysRolePermis by:Leftyer dt:2026-10-14 */
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), ids, "角色权限记录",
	)
}
