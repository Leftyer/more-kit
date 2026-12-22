/** morekit_service_sys_role.go 角色服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Leftyer/more-kit/internal/kitmapper"
	"github.com/Leftyer/more-kit/internal/kitrepository"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 权限项缓存兜底有效期：授权写入会立刻把缓存清空，TTL 只负责回收长期不访问的键 by:Leftyer dt:2026-12-20 */
const permisCacheTTL = 10 * time.Second

/** 权限项缓存：每个请求链里 requirePermis 常被连续调用多次，按账号缓存避免同一份授权反复查库 by:Leftyer dt:2026-12-20 */
var (
	permisCacheMu sync.RWMutex
	permisCache   = make(map[string]permisCacheEntry, 64)
	permisEpoch   atomic.Uint64
)

/** 单账号的授权项快照，纪元不一致即视为失效 by:Leftyer dt:2026-12-20 */
type permisCacheEntry struct {
	items  []PermisItem
	expire time.Time
	epoch  uint64
}

/** 授权写入成功后调用：清空全部缓存并推进纪元，避免读到旧授权 by:Leftyer dt:2026-12-20 */
func invalidatePermisCache() {
	permisEpoch.Add(1)
	permisCacheMu.Lock()
	clear(permisCache)
	permisCacheMu.Unlock()
}

/** 带缓存的授权项读取：系统上下文与无身份调用不进缓存，避免污染真实账号 by:Leftyer dt:2026-12-20 */
func currentPermisItemsCached(ctx context.Context) ([]PermisItem, error) {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` || kitrepository.IsSystemContext(ctx) {
		return currentPermisItems(ctx)
	}
	key, epoch := u.UserId(), permisEpoch.Load()
	permisCacheMu.RLock()
	entry, ok := permisCache[key]
	permisCacheMu.RUnlock()
	if ok && entry.epoch == epoch && time.Now().Before(entry.expire) {
		return entry.items, nil
	}
	items, err := currentPermisItems(ctx)
	if err != nil {
		return nil, err
	}
	permisCacheMu.Lock()
	permisCache[key] = permisCacheEntry{items: items, expire: time.Now().Add(permisCacheTTL), epoch: epoch}
	permisCacheMu.Unlock()
	return items, nil
}

/** ========================== 角色域 + 保留角色守卫 ========================== */

/** 角色域服务 by:Leftyer dt:2024-08-06 */
type SysRoleService struct{}

/** 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysRoleService() *SysRoleService {
	return &SysRoleService{}
}

/** 单条查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleSingle(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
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

/** 列表查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleList(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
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

/** 只查总数：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRoleCount(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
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

/** 分页查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) GetSysRolePage(ctx context.Context, query kitrepository.SysRoleQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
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

/** 新增角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) AddSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	defer invalidatePermisCache()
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
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysRole, kitrepository.SysRoleDto](role)}
}

/** 编辑角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) EditSysRole(ctx context.Context, dto kitrepository.SysRoleDto) kitutility.APIResult {
	defer invalidatePermisCache()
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

/** 保留角色判定 by:Leftyer dt:2024-08-06 */
func rootRoleCode(roleCode, id string) bool {
	return rootRoleCodes[roleCode] || kitrepository.IgnoreRootsRole(id)
}

/** 删除角色 by:Leftyer dt:2024-08-06 */
func (s *SysRoleService) RemoveSysRole(ctx context.Context, id string) kitutility.APIResult {
	defer invalidatePermisCache()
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

/** 批量删除 by:Leftyer dt:2024-08-06 */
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

/** 一次清掉角色授权与用户-角色绑定，避免删角色后矩阵与用户权限里留下悬空引用 by:Leftyer dt:2024-08-06 */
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
