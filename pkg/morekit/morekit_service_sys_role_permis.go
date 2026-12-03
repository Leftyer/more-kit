/* morekit_service_sys_role_permis.go 角色权限矩阵服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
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
	/* 逐条 Add 会留下半套授权，整批放进一个事务 */
	err := kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		txRepo := kitrepository.SysRolePermisRepo(tx)
		for _, e := range entities {
			if err := txRepo.Add(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fail("批量新增失败：" + err.Error())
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

/* resTypeMenu: 资源类型-菜单，与前端 RESOURCE_TYPE.MENU 同值；按钮=2、数据=6 由前端写入，此处只用菜单 */
const resTypeMenu = 1

/* actCodeView: 查看权限位码，与前端 isViewAction 同口径；回填只授查看，等于“菜单可见且能回显” */
const actCodeView = "VIEW"

/*
 * grantRoleMenus: 给角色补齐默认菜单授权（幂等，按 menuid|actionid 判重）。
 * 建角色即授全量、管理员再按需收回；升级回填与 AddSysRole 共用。
 * 授“查看”而非纯菜单行，设置页勾选可回显，保存不会静默抹掉已授权菜单。
 * by:Leftyer dt:2026-12-03
 */
func grantRoleMenus(ctx context.Context, roleId string) (int, error) {
	if roleId == "" {
		return 0, errors.New("角色ID不能为空")
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	granted, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		return 0, err
	}
	held := make(map[string]bool, len(granted))
	for _, g := range granted {
		held[g.MenuId+"|"+g.ActionId] = true
	}
	viewId := ""
	views, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysActionDto{ActCodeIn: []string{actCodeView}},
	)
	if err != nil {
		return 0, err
	}
	if len(views) > 0 {
		viewId = views[0].Id
	}
	cats, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysCategoryDto{CategoryTypeIn: []int{1, 3, 4}}, /* 模块、功能页(含命令分组)、设置子项 */
	)
	if err != nil {
		return 0, err
	}
	added := 0
	for _, c := range cats {
		/* 模块只做结构占位，挂空 actionId；功能页/设置子项挂查看位，才能在权限树里回显 */
		actionId := viewId
		if c.CategoryType == 1 {
			actionId = ""
		}
		if c.Id == "" || held[c.Id+"|"+actionId] {
			continue
		}
		if err := repo.Add(ctx, &kitrepository.SysRolePermis{
			RoleId: roleId, MenuId: c.Id, ActionId: actionId, ResourceType: resTypeMenu,
		}); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}

/*
 * EnsureRoleMenuGrants: 升级回填，给全部角色补齐默认菜单授权。
 * 调用方用 SnapshotInitOnce 保证只跑一次；函数本身幂等。
 * by:Leftyer dt:2026-12-03
 */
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
	if total > 0 {
		Logger("[EnsureRoleMenuGrants] 回填角色菜单授权 %d 条", total)
	}
	return total, nil
}
