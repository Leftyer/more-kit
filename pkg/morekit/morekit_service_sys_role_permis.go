/* morekit_service_sys_role_permis.go 角色权限矩阵服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* SysRolePermisService 角色权限矩阵服务 by:Leftyer dt:2024-08-06 */
type SysRolePermisService struct{}

/* protectedRoleCodes 受保护角色编码：改动其权限矩阵等于自我提权，只放行超管 by:Leftyer dt:2026-12-06 */
var protectedRoleCodes = map[string]struct{}{`super_admin`: {}, `root`: {}, `admin`: {}}

/* resourceTypeData 数据范围授权行的资源类型，只挂 dataScope/extensions，menuId 与 actionId 本就为空，须与前端 RESOURCE_TYPE.DATA 一致 by:Leftyer dt:2026-12-06 */
const resourceTypeData = 6

/* checkRolePermisGrantable 授权前置校验：非超管不得改动受保护角色；查不到角色时放行，交给后续流程报错 by:Leftyer dt:2026-12-06 */
func checkRolePermisGrantable(ctx context.Context, roleId string) error {
	if u := kitrepository.GetCurrentUserInfo(); u != nil && u.AccountType == rootAccountType {
		return nil
	}
	var query kitrepository.SysRoleDto
	query.Id = roleId
	role, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetSingle(ctx, query)
	if err != nil {
		return nil
	}
	if _, ok := protectedRoleCodes[strings.ToLower(strings.TrimSpace(role.RoleCode))]; ok {
		return errors.New(`该角色为系统保留角色，无权修改其权限`)
	}
	return nil
}

/* ManSysRolePermisService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/* GetSysRolePermisSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisSingle(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/* GetSysRolePermisList 列表查询 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisList(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`, ``, ``)
}

/* GetSysRolePermisCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisCount(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/* GetSysRolePermisPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisPage(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/* GetSysRolePermisByRole 按角色聚合授权，排序字面量 resourcetype,ctime by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitutility.APIResult {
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

/* AddSysRolePermis 新增授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) AddSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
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

/* BatchAddSysRolePermis 批量新增授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) BatchAddSysRolePermis(ctx context.Context, dtos []kitrepository.SysRolePermisDto) kitutility.APIResult {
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

/* EditSysRolePermis 编辑授权：先取原记录再按字段合并 权限矩阵常只回传被改动的那一格，整行覆盖会把 roleid 清空成孤儿授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) EditSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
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

/* RemoveSysRolePermis 删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), id, `角色权限记录`)
}

/* ClearByRole 清空指定角色的全部授权（软删），一次 IN 更新而不是逐行往返 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) ClearByRole(ctx context.Context, roleId string) kitutility.APIResult {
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

/* BatchRemoveSysRolePermis 批量删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), ids, `角色权限记录`)
}

/* resTypeMenu: 资源类型-菜单，与前端 RESOURCE_TYPE.MENU 同值；按钮=2、数据=6 由前端写入，此处只用菜单 by:Leftyer dt:2024-08-06 */
const resTypeMenu = 1

/* actCodeView: 查看权限位码，与前端 isViewAction 同口径；回填只授查看，等于“菜单可见且能回显” by:Leftyer dt:2024-08-06 */
const actCodeView = `VIEW`

/* grantRoleMenus: 给角色补齐默认菜单授权 by:Leftyer dt:2024-08-06 */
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

/* EnsureRoleMenuGrants: 升级回填，给全部角色补齐默认菜单授权 by:Leftyer dt:2024-08-06 */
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
