/** morekit_service_sys_role_permis.go 角色权限矩阵服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/Leftyer/more-kit/internal/kitauthz"
	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitmapper"
	"github.com/Leftyer/more-kit/internal/kitrepository"
	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** 角色权限矩阵服务 by:Leftyer dt:2024-08-06 */
type SysRolePermisService struct{}

/** 数据范围授权行的资源类型，只挂 dataScope/extensions，menuId 与 actionId 本就为空，须与前端 RESOURCE_TYPE.DATA 一致 by:Leftyer dt:2024-08-06 */
const resourceTypeData = 6

/** 授权前置校验：非超管不得改动受保护角色；角色不存在时直接拒绝，绝不按放行处理 by:Leftyer dt:2026-12-20 */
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
	if kitauthz.IsProtectedRole(role.RoleCode) {
		return errors.New(`该角色为系统保留角色，无权修改其权限`)
	}
	return nil
}

/** 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysRolePermisService() *SysRolePermisService {
	return &SysRolePermisService{}
}

/** 单条查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisSingle(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** 列表查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisList(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetList(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`, ``, ``)
}

/** 只查总数：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisCount(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetCount(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** 分页查询：需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisPage(ctx context.Context, query kitrepository.SysRolePermisQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), query, `角色权限记录`)
}

/** 按角色聚合授权，排序字面量 resourcetype,ctime；需 RoleInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetSysRolePermisByRole(ctx context.Context, roleId string) kitutility.APIResult {
	if err := requireReadPermis(ctx, `RoleInfoView`); err != nil {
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

/** 新增授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) AddSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	defer invalidatePermisCache()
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

/** 编辑授权：先取原记录再按字段合并 权限矩阵常只回传被改动的那一格，整行覆盖会把 roleid 清空成孤儿授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) EditSysRolePermis(ctx context.Context, dto kitrepository.SysRolePermisDto) kitutility.APIResult {
	defer invalidatePermisCache()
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

/** 删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) RemoveSysRolePermis(ctx context.Context, id string) kitutility.APIResult {
	defer invalidatePermisCache()
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), id, `角色权限记录`)
}

/** 批量删除授权 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) BatchRemoveSysRolePermis(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `RoleInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysRolePermisRepo(kitrepository.DBManager), ids, `角色权限记录`)
}

/** 单事务重写角色权限矩阵：校验可授权后删旧插新，任一步失败整体回滚 by:Leftyer dt:2024-08-06 */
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

/** 资源类型-菜单，与前端 RESOURCE_TYPE.MENU 同值；按钮=2、数据=6 由前端写入，此处只用菜单 by:Leftyer dt:2024-08-06 */
const resTypeMenu = 1

/** 只读动作位编码，唯一真源在 kitauthz.ActCodeView by:Leftyer dt:2024-08-06 */
const actCodeView = kitauthz.ActCodeView

/** 操作位码：与 sys_action.actcode 及前端 BUTTON 权限项同值；ADD/EDIT/DELETE/VIEW 供菜单域写读校验，UPLOAD/DOWNLOAD 供资源域（上传、导出）校验 by:Leftyer dt:2024-08-06 */
const (
	actCodeAdd      = `ADD`
	actCodeEdit     = `EDIT`
	actCodeDelete   = `DELETE`
	actCodeUpload   = `UPLOAD`
	actCodeDownload = `DOWNLOAD`
)

/** 给角色补齐默认菜单授权 by:Leftyer dt:2024-08-06 */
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

/** 授权判定统一转发 internal/kitauthz：门面只保留同名入口，引擎实现与缓存都在内部包 by:Leftyer dt:2026-12-22 */

/** 当前登录人的按钮级授权项，类型归 internal/kitauthz，门面保留原名导出 by:Leftyer dt:2026-12-22 */
type PermisItem = kitauthz.PermisItem

/** 门面启动时把日志与当前角色读取注入引擎，避免内部包反向依赖门面 by:Leftyer dt:2026-12-22 */
func init() {
	kitauthz.Logger = Logger
	kitauthz.RoleIDs = currentRoleIDs
}

/** 授权项全集（无缓存），转发 kitauthz.Items by:Leftyer dt:2026-12-22 */
func currentPermisItems(ctx context.Context) ([]PermisItem, error) { return kitauthz.Items(ctx) }

/** 清空授权项缓存并推进纪元，转发 kitauthz.InvalidatePermisCache by:Leftyer dt:2026-12-22 */
func invalidatePermisCache() { kitauthz.InvalidatePermisCache() }

/** 写操作前置校验，转发 kitauthz.RequirePermis by:Leftyer dt:2026-12-22 */
func requirePermis(ctx context.Context, menuTag, actionCode string) error {
	return kitauthz.RequirePermis(ctx, menuTag, actionCode)
}

/** 只读判定，转发 kitauthz.HasPermis by:Leftyer dt:2026-12-22 */
func hasPermis(ctx context.Context, menuTag, actionCode string) bool {
	return kitauthz.HasPermis(ctx, menuTag, actionCode)
}

/** 读接口前置校验，转发 kitauthz.RequireReadPermis by:Leftyer dt:2026-12-22 */
func requireReadPermis(ctx context.Context, menuTag string) error {
	return kitauthz.RequireReadPermis(ctx, menuTag)
}

/** 破坏性初始化准入，转发 kitauthz.RequireRootOrSystem by:Leftyer dt:2026-12-22 */
func RequireRootOrSystem(ctx context.Context) error {
	return kitauthz.RequireRootOrSystem(ctx, `仅超级管理员可重置系统数据`)
}

/** 带拒绝文案的保留账号准入，转发 kitauthz.RequireRootOrSystem by:Leftyer dt:2026-12-22 */
func requireRootOrSystem(ctx context.Context, denied string) error {
	return kitauthz.RequireRootOrSystem(ctx, denied)
}

/** 资源域动作判定，转发 kitauthz.RequireActionCode by:Leftyer dt:2026-12-22 */
func RequireActionCode(ctx context.Context, actionCode string) error {
	return kitauthz.RequireActionCode(ctx, actionCode)
}

/** 菜单或操作位变更后作废字典快照，转发 kitauthz.InvalidatePermisDict by:Leftyer dt:2026-12-22 */
func InvalidatePermisDict() { kitauthz.InvalidatePermisDict() }

/** 前端登录与菜单加载后拉一次，作为按钮显隐依据 by:Leftyer dt:2024-08-06 */
func (s *SysRolePermisService) GetCurrentPermis(ctx context.Context) kitutility.APIResult {
	items, err := currentPermisItems(ctx)
	if err != nil {
		return fail(`读取当前权限失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: items}
}

/** 升级回填只补管理角色的菜单授权：非管理角色默认零授权，避免回填把读权限放大到全体账号 by:Leftyer dt:2026-12-20 */
func EnsureRoleMenuGrants(ctx context.Context) (int, error) {
	defer invalidatePermisCache()
	roles, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{})
	if err != nil {
		return 0, err
	}
	total := 0
	for _, r := range roles {
		if !kitauthz.IsProtectedRole(r.RoleCode) {
			continue
		}
		n, err := grantRoleMenus(ctx, r.Id)
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
