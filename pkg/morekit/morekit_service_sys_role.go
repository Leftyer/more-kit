/** morekit_service_sys_role.go 角色服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** ========================== 角色域 + 保留角色守卫 ========================== by:Leftyer dt:2024-08-06 */

/** SysRoleService 角色域服务 by:Leftyer dt:2024-08-06 */
type SysRoleService struct{}

/** ManSysRoleService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysRoleService() *SysRoleService {
	return &SysRoleService{}
}

/** GetSysRoleSingle 单条查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleSingle(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	role, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该角色`)
		}
		return fail(`查询角色失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role)}
}

/** GetSysRoleList 列表查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleList(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	dto.SortField = `sortorder`
	dto.SortType = orderAsc
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail(`获取角色列表失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysRole, kitrepository.SysRoleDto](list)}
}

/** GetSysRoleCount 只查总数：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleCount(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	total, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetCount(ctx, dto)
	if err != nil {
		return fail(`统计角色数量失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: total}
}

/** GetSysRolePage 分页查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRolePage(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	dto := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](query)
	dto.IgnoreRoot = true
	pageRes, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetPage(ctx, dto)
	if err != nil {
		return fail(`分页查询角色失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitutility.PageResult[kitrepository.SysRoleDto]{List: kitmapper.MapperBatch[*kitrepository.SysRole, *kitrepository.SysRoleDto](pageRes.List), Total: pageRes.Total}}
}

/** AddSysRole 新增角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) AddSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.RoleCode, dto.RoleName = strings.TrimSpace(dto.RoleCode), strings.TrimSpace(dto.RoleName)
	if dto.RoleCode == `` {
		return fail(`角色编码不能为空`)
	}
	if dto.RoleName == `` {
		return fail(`角色名称不能为空`)
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`角色编码已存在，不能重复添加`)
	}

	list, err = repo.GetList(ctx, kitrepository.SysRoleDto{})
	if err != nil {
		return fail(`获取角色排序失败：` + err.Error())
	}
	maxSort := 0
	for _, item := range list {
		maxSort = max(maxSort, item.SortOrder)
	}
	dto.SortOrder = maxSort + 1

	role := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Add(ctx, role); err != nil {
		return fail(`新增角色失败：` + err.Error())
	}
	if _, err := grantRoleMenus(ctx, role.Id); err != nil {
		return fail(`角色已创建但默认授权失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role)}
}

/** EditSysRole 编辑角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) EditSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`角色ID不能为空`)
	}
	dto.RoleCode, dto.RoleName = strings.TrimSpace(dto.RoleCode), strings.TrimSpace(dto.RoleName)
	if dto.RoleCode == `` {
		return fail(`角色编码不能为空`)
	}
	if dto.RoleName == `` {
		return fail(`角色名称不能为空`)
	}

	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)

	oldRole, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该角色`)
		}
		return fail(`查询角色失败：` + err.Error())
	}

	if rootRoleCode(oldRole.RoleCode, oldRole.Id) && dto.RoleCode != oldRole.RoleCode {
		return fail(`系统保留角色的角色编码不允许修改`)
	}

	if dto.RoleCode != oldRole.RoleCode {
		list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: dto.RoleCode})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			return fail(`角色编码已存在，不能重复`)
		}
	}

	if dto.SortOrder == 0 {
		dto.SortOrder = oldRole.SortOrder
	}

	updateRole := kitmapper.MapperSingle[kitrepository.SysRoleDto, *kitrepository.SysRole](dto)
	if err := repo.Edit(ctx, updateRole); err != nil {
		return fail(`编辑角色失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](updateRole)}
}

/** rootRoleCode 保留角色判定 by:Leftyer dt:2024-08-06 */
func rootRoleCode(roleCode, id string) bool {
	return rootRoleCodes[roleCode] || kitrepository.IgnoreRootsRole(id)
}

/** RemoveSysRole 删除角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) RemoveSysRole(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if id == `` {
		return fail(`角色ID不能为空`)
	}
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	role, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该角色`)
		}
		return fail(`查询角色失败：` + err.Error())
	}
	if rootRoleCode(role.RoleCode, id) {
		return fail(`该角色为系统保留角色，禁止删除`)
	}
	if err := repo.Remove(ctx, id); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该角色`)
		}
		return fail(`删除角色失败：` + err.Error())
	}
	if err := clearRoleAssets(ctx, []string{id}); err != nil {
		return fail(`角色已删除，但清理授权或用户绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgDeleteOK}
}

/** BatchRemoveSysRole 批量删除 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) BatchRemoveSysRole(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	if len(ids) == 0 {
		return fail(`角色ID列表不能为空`)
	}
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	roles, err := repo.GetList(ctx, kitrepository.SysRoleDto{IdIn: ids})
	if err != nil {
		return fail(`查询角色失败：` + err.Error())
	}
	rootSet := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		if rootRoleCode(role.RoleCode, role.Id) {
			rootSet[role.Id] = struct{}{}
		}
	}
	filtered := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, isRoot := rootSet[id]; !isRoot {
			filtered = append(filtered, id)
		}
	}
	if len(filtered) == 0 {
		return fail(`所选角色均为系统保留角色，禁止删除`)
	}
	if err := repo.BatchRemove(ctx, filtered); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到符合条件的角色`)
		}
		if errors.Is(err, kitrepository.ErrEmptyList) {
			return fail(`ID列表为空`)
		}
		return fail(`批量删除角色失败：` + err.Error())
	}
	if err := clearRoleAssets(ctx, filtered); err != nil {
		return fail(`角色已删除，但清理授权或用户绑定失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgBatchDeleteOK}
}

/** clearRoleAssets 一次清掉角色授权与用户-角色绑定，避免删角色后矩阵与用户权限里留下悬空引用 by:Leftyer dt:2024-08-06 */
func clearRoleAssets(ctx context.Context, roleIds []string) error {
	if len(roleIds) == 0 {
		return nil
	}
	permisRepo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	permisList, err := permisRepo.GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roleIds})
	if err != nil {
		return err
	}
	permisIds := make([]string, 0, len(permisList))
	for _, rp := range permisList {
		permisIds = append(permisIds, rp.Id)
	}
	if len(permisIds) > 0 {
		if err := permisRepo.BatchRemove(ctx, permisIds); err != nil {
			return err
		}
	}

	bindRepo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	bindList, err := bindRepo.GetList(ctx, kitrepository.SysUserOrgRoleDto{RoleIdIn: roleIds})
	if err != nil {
		return err
	}
	bindIds := make([]string, 0, len(bindList))
	for _, uor := range bindList {
		bindIds = append(bindIds, uor.Id)
	}
	if len(bindIds) == 0 {
		return nil
	}
	return bindRepo.BatchRemove(ctx, bindIds)
}

/** morekit_service_sys_role_permis.go 角色权限矩阵服务门面 by:Leftyer dt:2024-08-06 */

/** SysRolePermisService 角色权限矩阵服务 by:Leftyer dt:2024-08-06 */
type SysRolePermisService struct{}

/** protectedRoleCodes 受保护角色编码：改动其权限矩阵等于自我提权，只放行超管 by:Leftyer dt:2024-08-06 */
var protectedRoleCodes = map[string]struct{}{`super_admin`: {}, `root`: {}, `admin`: {}}

/** resourceTypeData 数据范围授权行的资源类型，只挂 dataScope/extensions，menuId 与 actionId 本就为空，须与前端 RESOURCE_TYPE.DATA 一致 by:Leftyer dt:2024-08-06 */
const resourceTypeData = 6

/** checkRolePermisGrantable 授权前置校验：非超管不得改动受保护角色；查不到角色时放行，交给后续流程报错 by:Leftyer dt:2024-08-06 */
func checkRolePermisGrantable(ctx context.Context, roleId string) error {
	if u := kitrepository.CurrentUser(ctx); u != nil && u.AccountType == rootAccountType {
		return nil
	}
	var query kitrepository.SysRoleDto
	query.Id = roleId
	role, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetSingle(ctx, query)
	if err != nil {
		return fmt.Errorf(`校验角色是否可授权失败: %w`, err)
	}
	if _, ok := protectedRoleCodes[strings.ToLower(strings.TrimSpace(role.RoleCode))]; ok {
		return errors.New(`该角色为系统保留角色，无权修改其权限`)
	}
	return nil
}

/** ManSysRolePermisService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/** GetSysRolePermisSingle 单条查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisSingle(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** GetSysRolePermisList 列表查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisList(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetList(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`, ``, ``)
}

/** GetSysRolePermisCount 只查总数：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisCount(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetCount(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** GetSysRolePermisPage 分页查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisPage(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** GetSysRolePermisByRole 按角色聚合授权，排序字面量 resourcetype,ctime；需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	if roleId == `` {
		return fail(`角色ID不能为空`)
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysRolePermisDto{RoleId: roleId, SortField: `resourcetype,ctime`, SortType: orderAsc},
	)
	if err != nil {
		return fail(`查询角色权限失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: kitmapper.MapperBatch[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](list)}
}

/** AddSysRolePermis 新增授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) AddSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.RoleId == `` {
		return fail(`角色ID不能为空`)
	}
	if dto.ActionId == `` && dto.MenuId == `` && dto.ResourceType != resourceTypeData {
		return fail(`操作ID与菜单ID至少填一项`)
	}
	if err := checkRolePermisGrantable(ctx, dto.RoleId); err != nil {
		return fail(err.Error())
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	held, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: dto.RoleId})
	if err != nil {
		return fail(`校验授权失败：` + err.Error())
	}
	for _, h := range held {
		if h.MenuId == dto.MenuId && h.ActionId == dto.ActionId {
			return fail(`该角色已拥有此菜单授权，不能重复添加`)
		}
	}
	rp := kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](dto)
	if err := repo.Add(ctx, rp); err != nil {
		return fail(`新增角色权限失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](rp)}
}

/** BatchAddSysRolePermis 批量新增授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) BatchAddSysRolePermis(ctx context.Context, dtos []kitrepository.SysRolePermisDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if len(dtos) == 0 {
		return fail(`权限数据不能为空`)
	}
	roleIds := make([]string, 0, len(dtos))
	checked := make(map[string]struct{}, len(dtos))
	for _, d := range dtos {
		if d.RoleId == `` {
			return fail(`存在角色ID为空的记录`)
		}
		if d.ActionId == `` && d.MenuId == `` && d.ResourceType != resourceTypeData {
			return fail(`存在操作ID与菜单ID同时为空的记录`)
		}
		if _, ok := checked[d.RoleId]; !ok {
			if err := checkRolePermisGrantable(ctx, d.RoleId); err != nil {
				return fail(err.Error())
			}
			checked[d.RoleId] = struct{}{}
		}
		roleIds = append(roleIds, d.RoleId)
	}
	held := make(map[string]bool, len(dtos))
	exist, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roleIds})
	if err != nil {
		return fail(`校验授权失败：` + err.Error())
	}
	for _, e := range exist {
		held[e.RoleId+`|`+e.MenuId+`|`+e.ActionId] = true
	}
	entities := make([]*kitrepository.SysRolePermis, 0, len(dtos))
	for _, d := range dtos {
		key := d.RoleId + `|` + d.MenuId + `|` + d.ActionId
		if held[key] {
			continue
		}
		held[key] = true
		entities = append(entities, kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](d))
	}
	if len(entities) == 0 {
		return kitutility.APIResult{Code: 1, Message: `批量新增成功，无新增授权`}
	}
	err = kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysRolePermisRepo(tx)
		for _, e := range entities {
			if err := txRepo.Add(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fail(`批量新增失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `批量新增成功，共 ` + strconv.Itoa(len(entities)) + ` 条`}
}

/** EditSysRolePermis 编辑授权：先取原记录再按字段合并 权限矩阵常只回传被改动的那一格，整行覆盖会把 roleid 清空成孤儿授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) EditSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`记录ID不能为空`)
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	rp, err := repo.GetSingle(ctx, kitrepository.SysRolePermisDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该记录`)
		}
		return fail(`查询失败：` + err.Error())
	}
	if dto.RoleId != `` {
		rp.RoleId = dto.RoleId
	}
	if dto.MenuId != `` {
		rp.MenuId = dto.MenuId
	}
	if dto.ActionId != `` {
		rp.ActionId = dto.ActionId
	}
	if dto.ResourceType != 0 {
		rp.ResourceType = dto.ResourceType
	}
	if dto.DataScope != 0 {
		rp.DataScope = dto.DataScope
	}
	if dto.Extensions != `` {
		rp.Extensions = dto.Extensions
	}
	if dto.Remark != `` {
		rp.Remark = dto.Remark
	}
	if err := repo.Edit(ctx, rp); err != nil {
		return fail(`编辑失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysRolePermis, kitrepository.SysRolePermisDto](rp)}
}

/** RemoveSysRolePermis 删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), id, `角色权限记录`)
}

/** ClearByRole 清空指定角色的全部授权（软删），一次 IN 更新而不是逐行往返 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) ClearByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if roleId == `` {
		return fail(`角色ID不能为空`)
	}
	if err := checkRolePermisGrantable(ctx, roleId); err != nil {
		return fail(err.Error())
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		return fail(`查询角色权限失败：` + err.Error())
	}
	if len(list) == 0 {
		return kitutility.APIResult{Code: 1, Message: `清除成功`}
	}
	ids := make([]string, 0, len(list))
	for _, rp := range list {
		ids = append(ids, rp.Id)
	}
	if err := repo.BatchRemove(ctx, ids); err != nil {
		return fail(`清除失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `清除成功`}
}

/** BatchRemoveSysRolePermis 批量删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), ids, `角色权限记录`)
}

/** ReplaceRolePermis 单事务重写角色权限矩阵：校验可授权后删旧插新，任一步失败整体回滚 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) ReplaceRolePermis(ctx context.Context, roleId string, dtos []kitrepository.SysRolePermisDto) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if roleId == `` {
		return fail(`角色ID不能为空`)
	}
	if err := checkRolePermisGrantable(ctx, roleId); err != nil {
		return fail(err.Error())
	}
	/** 入参只认目标角色，避免一次请求顺带改到别的角色；同键重复直接去重 by:Leftyer dt:2024-08-06 */
	entities := make([]*kitrepository.SysRolePermis, 0, len(dtos))
	seen := make(map[string]struct{}, len(dtos))
	for _, d := range dtos {
		if d.RoleId != roleId {
			return fail(`存在不归属该角色的授权记录`)
		}
		if d.ActionId == `` && d.MenuId == `` && d.ResourceType != resourceTypeData {
			return fail(`存在操作ID与菜单ID同时为空的记录`)
		}
		key := d.MenuId + `|` + d.ActionId + `|` + strconv.Itoa(d.ResourceType)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		entities = append(entities, kitmapper.MapperSingle[kitrepository.SysRolePermisDto, *kitrepository.SysRolePermis](d))
	}
	err := kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysRolePermisRepo(tx)
		old, listErr := txRepo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
		if listErr != nil {
			return fmt.Errorf(`读取原权限失败: %w`, listErr)
		}
		if len(old) > 0 {
			ids := make([]string, 0, len(old))
			for _, rp := range old {
				ids = append(ids, rp.Id)
			}
			if err := txRepo.BatchRemove(ctx, ids); err != nil {
				return fmt.Errorf(`清空原权限失败: %w`, err)
			}
		}
		for _, e := range entities {
			if err := txRepo.Add(ctx, e); err != nil {
				return fmt.Errorf(`写入新权限失败: %w`, err)
			}
		}
		return nil
	})
	if err != nil {
		return fail(`保存权限失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `保存成功，共 ` + strconv.Itoa(len(entities)) + ` 条`}
}

/** resTypeMenu: 资源类型-菜单，与前端 RESOURCE_TYPE.MENU 同值；按钮=2、数据=6 由前端写入，此处只用菜单 by:Leftyer dt:2024-08-06 */
const resTypeMenu = 1

/** actCodeView: 查看权限位码，与前端 isViewAction 同口径；回填只授查看，等于“菜单可见且能回显” by:Leftyer dt:2024-08-06 */
const actCodeView = `VIEW`

/** 操作位码：与 sys_action.actcode 及前端 BUTTON 权限项同值；ADD/EDIT/DELETE/VIEW 供菜单域写读校验，UPLOAD/DOWNLOAD 供资源域（上传、导出）校验 by:Leftyer dt:2024-08-06 */
const (
	actCodeAdd      = `ADD`
	actCodeEdit     = `EDIT`
	actCodeDelete   = `DELETE`
	actCodeUpload   = `UPLOAD`
	actCodeDownload = `DOWNLOAD`
)

/** grantRoleMenus: 给角色补齐默认菜单授权 by:Leftyer dt:2024-08-06 */
func grantRoleMenus(ctx context.Context, roleId string) (int, error) {
	if roleId == `` {
		return 0, errors.New(`角色ID不能为空`)
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	granted, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		return 0, err
	}
	held := make(map[string]bool, len(granted))
	for _, g := range granted {
		held[g.MenuId+`|`+g.ActionId] = true
	}
	viewId := ``
	views, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysActionDto{ActCodeIn: []string{actCodeView}})
	if err != nil {
		return 0, err
	}
	if len(views) > 0 {
		viewId = views[0].Id
	}
	cats, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysCategoryDto{CategoryTypeIn: []int{1, 3, 4}})
	if err != nil {
		return 0, err
	}
	pending := make([]*kitrepository.SysRolePermis, 0, len(cats))
	for _, c := range cats {
		actionId := viewId
		if c.CategoryType == 1 {
			actionId = ``
		}
		if c.Id == `` || held[c.Id+`|`+actionId] {
			continue
		}
		held[c.Id+`|`+actionId] = true
		pending = append(pending, &kitrepository.SysRolePermis{RoleId: roleId, MenuId: c.Id, ActionId: actionId, ResourceType: resTypeMenu})
	}
	if len(pending) == 0 {
		return 0, nil
	}
	err = kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysRolePermisRepo(tx)
		for _, p := range pending {
			if err := txRepo.Add(ctx, p); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(pending), nil
}

/** PermisItem 当前登录人的按钮级授权项：菜单 tag 配操作位 code，前端直接用于按钮显隐 by:Leftyer dt:2024-08-06 */
type PermisItem struct {
	MenuTag    string `json:"menuTag"`
	ActionCode string `json:"actionCode"`
}

/** permisDictTTL 菜单与操作位字典的缓存时长：字典低频变更，写入口显式失效兜底 by:Leftyer dt:2024-08-06 */
const permisDictTTL = 60 * time.Second

/** permisDictSnapshot 字典快照：dbKey 区分库句柄，stamp 判过期，map 发布后只读 by:Leftyer dt:2024-08-06 */
type permisDictSnapshot struct {
	dbKey         string
	stamp         time.Time
	tagOf, codeOf map[string]string
}

var (
	permisDictMu   sync.Mutex
	permisDictSnap permisDictSnapshot
)

/** InvalidatePermisDict 菜单或操作位变更后调用，立即作废字典快照，避免 60s 内用旧 tag/code 判权限 by:Leftyer dt:2024-08-06 */
func InvalidatePermisDict() {
	permisDictMu.Lock()
	permisDictSnap = permisDictSnapshot{}
	permisDictMu.Unlock()
}

/** loadPermisDict 读菜单与操作位字典：命中快照直接复用，否则回源两表并刷新 by:Leftyer dt:2024-08-06 */
func loadPermisDict(ctx context.Context) (map[string]string, map[string]string, error) {
	dbKey := fmt.Sprintf(`%p`, kitrepository.DBManager.Raw())
	permisDictMu.Lock()
	if snap := permisDictSnap; snap.dbKey == dbKey && time.Since(snap.stamp) < permisDictTTL {
		permisDictMu.Unlock()
		return snap.tagOf, snap.codeOf, nil
	}
	permisDictMu.Unlock()
	cats, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysCategoryDto{})
	if err != nil {
		return nil, nil, err
	}
	acts, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysActionDto{})
	if err != nil {
		return nil, nil, err
	}
	tagOf, codeOf := make(map[string]string, len(cats)), make(map[string]string, len(acts))
	for _, c := range cats {
		if c.Tag != `` {
			tagOf[c.Id] = c.Tag
		}
	}
	for _, a := range acts {
		if a.ActCode != `` {
			codeOf[a.Id] = a.ActCode
		}
	}
	permisDictMu.Lock()
	permisDictSnap = permisDictSnapshot{dbKey: dbKey, stamp: time.Now(), tagOf: tagOf, codeOf: codeOf}
	permisDictMu.Unlock()
	return tagOf, codeOf, nil
}

/** currentPermisItems 组装授权项全集：根角色按全部菜单×全部操作位展开，其余按角色授权表翻译成 tag|code by:Leftyer dt:2024-08-06 */
func currentPermisItems(ctx context.Context) ([]PermisItem, error) {
	tagOf, codeOf, err := loadPermisDict(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]PermisItem, 0, len(tagOf)*len(codeOf))
	roles := currentRoleIDs(ctx)
	/** 无角色即无授权：空了直接短路，避免 RoleIdIn 空条件退化成全表授权 by:Leftyer dt:2024-08-06 */
	if len(roles) == 0 {
		return nil, nil
	}
	if isRoot(ctx, roles) {
		for _, tag := range tagOf {
			for _, code := range codeOf {
				items = append(items, PermisItem{MenuTag: tag, ActionCode: code})
			}
		}
		return items, nil
	}
	perms, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roles})
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		tag, ok := tagOf[p.MenuId]
		if !ok {
			continue
		}
		code, ok := codeOf[p.ActionId]
		if !ok {
			continue
		}
		if _, dup := seen[tag+`|`+code]; dup {
			continue
		}
		seen[tag+`|`+code] = struct{}{}
		items = append(items, PermisItem{MenuTag: tag, ActionCode: code})
	}
	return items, nil
}

/** RequireRootOrSystem 破坏性初始化操作的准入判定：系统调用或超级管理员放行，其余一律拒绝 by:Leftyer dt:2024-08-06 */
func RequireRootOrSystem(ctx context.Context) error {
	return requireRootOrSystem(ctx, `仅超级管理员可重置系统数据`)
}

/** requireRootOrSystem 上述判定的共用实现，denied 为已登录普通账号被拒时的文案 by:Leftyer dt:2024-08-06 */
func requireRootOrSystem(ctx context.Context, denied string) error {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		if kitrepository.IsSystemContext(ctx) {
			return nil
		}
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	if isRootUser(u.AccountType, u.UserId()) {
		return nil
	}
	return errors.New(denied)
}

/** permisMatched 授权项匹配：menuTag 为空表示不限菜单 by:Leftyer dt:2024-08-06 */
func permisMatched(ctx context.Context, menuTag, actionCode string) (bool, error) {
	items, err := currentPermisItems(ctx)
	if err != nil {
		return false, err
	}
	for _, it := range items {
		if it.ActionCode == actionCode && (menuTag == `` || it.MenuTag == menuTag) {
			return true, nil
		}
	}
	return false, nil
}

/** requirePermis 写操作前置校验：无身份快照一律拒绝，仅系统调用标记放行；其余按 MenuTag|ActionCode 命中判定，root 角色靠权限全量而非此处 bypass by:Leftyer dt:2024-08-06 */
func requirePermis(ctx context.Context, menuTag, actionCode string) error {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		if kitrepository.IsSystemContext(ctx) {
			return nil
		}
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	ok, err := permisMatched(ctx, menuTag, actionCode)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return errors.New(`当前账号没有该操作的授权`)
}

/** hasPermis 只读判定：系统上下文直接放行，其余按 MenuTag|ActionCode 命中授权项 by:Leftyer dt:2024-08-06 */
func hasPermis(ctx context.Context, menuTag, actionCode string) bool {
	if kitrepository.IsSystemContext(ctx) {
		return true
	}
	ok, _ := permisMatched(ctx, menuTag, actionCode)
	return ok
}

/** requireReadPermis 读接口前置校验：命中直接返回 nil，否则返回与写接口同口径的拒绝文案 by:Leftyer dt:2024-08-06 */
func requireReadPermis(ctx context.Context, menuTag, actionCode string) error {
	if hasPermis(ctx, menuTag, actionCode) {
		return nil
	}
	if kitrepository.CurrentUser(ctx) == nil {
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	return errors.New(`当前账号没有该操作的授权`)
}

/** RequireActionCode 资源域动作判定：不绑定具体菜单，任一菜单带该动作码即放行，系统上下文放行 by:Leftyer dt:2024-08-06 */
func RequireActionCode(ctx context.Context, actionCode string) error {
	if kitrepository.IsSystemContext(ctx) {
		return nil
	}
	if u := kitrepository.CurrentUser(ctx); u == nil || u.UserId() == `` {
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	ok, err := permisMatched(ctx, ``, actionCode)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return errors.New(`当前账号没有该操作的授权`)
}

/** GetCurrentPermis 前端登录与菜单加载后拉一次，作为按钮显隐依据 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetCurrentPermis(ctx context.Context) kitutility.APIResult {
	items, err := currentPermisItems(ctx)
	if err != nil {
		return fail(`读取当前权限失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: items}
}

/** EnsureRoleMenuGrants: 升级回填，给全部角色补齐默认菜单授权 by:Leftyer dt:2024-08-06 */
func EnsureRoleMenuGrants(ctx context.Context) (int, error) {
	roles, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{})
	if err != nil {
		return 0, err
	}
	total := 0
	for _, r := range roles {
		n, err := grantRoleMenus(ctx, r.Id)
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
