/* morekit_service_sys_role.go 角色服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_sys_role.go : role + reserved guard ==========================
   by:Leftyer dt:2026-10-14 */

/* SysRoleService by:Leftyer dt:2026-10-14 */
type SysRoleService struct{}

/* ManSysRoleService : constructor by:Leftyer dt:2026-10-14 */
func ManSysRoleService() *SysRoleService {
	return &SysRoleService{}
}

/* GetSysRoleSingle by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleSingle(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	role, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role),
	}
}

/* GetSysRoleList by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleList(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	dto.SortField = `sortorder`
	dto.SortType = orderAsc
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取角色列表失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgQueryOK,
		Data: kitmapper.MapperBatch[*kitrepository.SysRole, kitrepository.SysRoleDto](list),
	}
}

/* GetSysRoleCount by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRoleCount(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail("统计角色数量失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: total}
}

/* GetSysRolePage by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) GetSysRolePage(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail("分页查询角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitutility.PageResult[kitrepository.SysRoleDto]{
		List:  kitmapper.MapperBatch[*kitrepository.SysRole, *kitrepository.SysRoleDto](pageRes.List),
		Total: pageRes.Total,
	}}
}

/* AddSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) AddSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode})
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("角色编码已存在，不能重复添加")
	}

	if list, err := repo.GetList(ctx, kitrepository.SysRoleDto{}); err == nil {
		maxSort := 0
		for _, item := range list {
			maxSort = max(maxSort, item.SortOrder)
		}
		dto.SortOrder = maxSort + 1
	}

	role := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Add(ctx, role); err != nil {
		return fail("新增角色失败：" + err.Error())
	}
	/* 默认菜单授权：新角色开箱可用，管理员再按需收回；失败不回滚，如实告知 */
	if _, err := grantRoleMenus(ctx, role.Id); err != nil {
		return fail("角色已创建但默认授权失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role),
	}
}

/* EditSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) EditSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("角色ID不能为空")
	}
	if dto.RoleCode == "" {
		return fail("角色编码不能为空")
	}
	if dto.RoleName == "" {
		return fail("角色名称不能为空")
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	oldRole, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该角色")
		}
		return fail("查询角色失败：" + err.Error())
	}

	if dto.RoleCode != oldRole.RoleCode {
		list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode})
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("角色编码已存在，不能重复")
		}
	}

	if dto.SortOrder == 0 {
		dto.SortOrder = oldRole.SortOrder
	}

	updateRole := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Edit(ctx, updateRole); err != nil {
		return fail("编辑角色失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](updateRole),
	}
}

/* RemoveSysRole : reserved-role guard by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) RemoveSysRole(ctx context.Context, id string) kitutility.APIResult {
	if id == "" {
		return fail("角色ID不能为空")
	}
	if kitrepository.IgnoreRootsRole(id) {
		return fail("该角色为系统保留角色，禁止删除")
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该角色")
		}
		return fail("删除角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/* BatchRemoveSysRole by:Leftyer dt:2026-10-14 */
func (s *SysRoleService) BatchRemoveSysRole(ctx context.Context, ids []string) kitutility.APIResult {
	if len(ids) == 0 {
		return fail("角色ID列表不能为空")
	}
	filtered := ids[:0]
	for _, id := range ids {
		if !kitrepository.IgnoreRootsRole(id) {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		return fail("所选角色均为系统保留角色，禁止删除")
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).BatchRemove(ctx, filtered); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到符合条件的角色")
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail("ID列表为空")
		}
		return fail("批量删除角色失败：" + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}
