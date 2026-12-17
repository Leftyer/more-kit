/** morekit_service_sys_action.go 权限位（操作点）服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** SysActionService 权限位服务封装 by:Leftyer dt:2024-08-06 */
type SysActionService struct{}

/** ManSysActionService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysActionService() *SysActionService { return &SysActionService{} }

/** GetSysActionSingle 转调通用单条查询 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionSingle(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionList 默认按 sortorder 升序（历史列名，无下划线） by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionList(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`, `sortorder`, orderAsc)
}

/** GetSysActionCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionCount(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionPage 分页查询操作列表 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionPage(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, `操作`)
}

/** GetSysActionGrouped 按（资源类型, 分组类型）复合键聚合 SortField 直接写 'grouptype,sortorder'（历史列名，不要改名） 这是操作域里唯一不用通用查询形态的列表 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) GetSysActionGrouped(ctx context.Context, query kitrepository.SysActionQuery) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysActionQuery, kitrepository.SysActionDto](query)
	dto.SortField = `grouptype,sortorder`
	dto.SortType = orderAsc
	list, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail(`获取操作列表失败：` + err.Error())
	}
	all := kitmapper.MapperBatch[*kitrepository.SysAction, kitrepository.SysActionDto](list)
	type groupItem struct {
		ResourceType int                          `json:"resourceType"`
		GroupType    int                          `json:"groupType"`
		Items        []kitrepository.SysActionDto `json:"items"`
	}
	groupMap := make(map[string]*groupItem)
	groups := make([]*groupItem, 0)
	for _, a := range all {
		key := fmt.Sprintf(`%d_%d`, a.ResourceType, a.GroupType)
		g, ok := groupMap[key]
		if !ok {
			g = &groupItem{ResourceType: a.ResourceType, GroupType: a.GroupType}
			groupMap[key] = g
			groups = append(groups, g)
		}
		g.Items = append(g.Items, a)
	}
	return kitutility.APIResult{Code: 1, Message: msgQueryOK, Data: groups}
}

/** maxActionBit 权限位上限：位掩码按 2 倍递推，越过此值继续左移会与既有位重叠或回绕成负数 by:Leftyer dt:2024-08-06 */
const maxActionBit = 1 << 30

/** AddSysAction 新增操作： 唯一性范围是（操作编码, 资源类型, 分组类型） 权限位按同组最大值乘 2 递推，排序号顺延；位运算留在服务层，不进仓储 用内置 max 计算排序号 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) AddSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	dto.ActCode, dto.ActName = strings.TrimSpace(dto.ActCode), strings.TrimSpace(dto.ActName)
	if dto.ActCode == `` {
		return fail(`操作编码不能为空`)
	}
	if dto.ActName == `` {
		return fail(`操作名称不能为空`)
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`同资源类型及同分组下，操作编码已存在，不能重复添加`)
	}

	group, err := repo.GetList(ctx, kitrepository.SysActionDto{GroupType: dto.GroupType, ResourceType: dto.ResourceType})
	if err != nil {
		return fail(`计算操作权限位失败：` + err.Error())
	}
	dto.BitFlag, dto.SortOrder = 1, 1
	for _, item := range group {
		if item.BitFlag >= maxActionBit {
			return fail(fmt.Sprintf(`同资源同分组下的操作已达权限位上限（%d），请换分组后再新增`, maxActionBit))
		}
		dto.BitFlag = max(dto.BitFlag, item.BitFlag*2)
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Add(ctx, act); err != nil {
		return fail(`新增操作失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/** EditSysAction 编辑操作：零值字段回填旧记录，仅当唯一键维度变化时才重新查重 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) EditSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`操作ID不能为空`)
	}
	dto.ActCode, dto.ActName = strings.TrimSpace(dto.ActCode), strings.TrimSpace(dto.ActName)
	if dto.ActCode == `` {
		return fail(`操作编码不能为空`)
	}
	if dto.ActName == `` {
		return fail(`操作名称不能为空`)
	}
	if dto.BitFlag < 0 || dto.BitFlag > maxActionBit {
		return fail(fmt.Sprintf(`权限位必须在 1 ~ %d 之间`, maxActionBit))
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	oldAct, err := repo.GetSingle(ctx, kitrepository.SysActionDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该操作`)
		}
		return fail(`查询操作失败：` + err.Error())
	}

	if dto.ResourceType == 0 {
		dto.ResourceType = oldAct.ResourceType
	}
	if dto.GroupType == 0 {
		dto.GroupType = oldAct.GroupType
	}
	if dto.BitFlag == 0 {
		dto.BitFlag = oldAct.BitFlag
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldAct.SortOrder
	}

	if dto.ActCode != oldAct.ActCode || dto.ResourceType != oldAct.ResourceType || dto.GroupType != oldAct.GroupType {
		list, err := repo.GetList(ctx, kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			return fail(`同资源类型及同分组下，操作编码已存在，不能重复`)
		}
	}

	if dto.BitFlag != oldAct.BitFlag {
		sameGroup, err := repo.GetList(ctx, kitrepository.SysActionDto{ResourceType: dto.ResourceType, GroupType: dto.GroupType})
		if err != nil {
			return fail(`校验权限位失败：` + err.Error())
		}
		for _, other := range sameGroup {
			if other.Id != dto.Id && other.BitFlag == dto.BitFlag {
				return fail(fmt.Sprintf(`权限位 %d 已被同分组的操作「%s」占用，请换一个`, dto.BitFlag, other.ActName))
			}
		}
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Edit(ctx, act); err != nil {
		return fail(`编辑操作失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act)}
}

/** RemoveSysAction 软删除，删完清掉引用该操作的授权位 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) RemoveSysAction(ctx context.Context, id string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	res := kitrepository.CrudRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), id, `操作`)
	if res.Code != 1 {
		return res
	}
	if err := clearRolePermisByActions(ctx, []string{id}); err != nil {
		return fail(`操作已删除，但清理角色授权失败：` + err.Error())
	}
	return res
}

/** BatchRemoveSysAction 批量软删除，删完整批清掉引用这些操作的授权位 by:Leftyer dt:2024-08-06 */
func (s *SysActionService) BatchRemoveSysAction(ctx context.Context, ids []string) kitutility.APIResult {
	defer InvalidatePermisDict()
	if err := requirePermis(ctx, `ActionInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	res := kitrepository.CrudBatchRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), ids, `操作`)
	if res.Code != 1 {
		return res
	}
	if err := clearRolePermisByActions(ctx, ids); err != nil {
		return fail(`操作已删除，但清理角色授权失败：` + err.Error())
	}
	return res
}

/** clearRolePermisByActions 按 actionid IN 一次清掉授权行，避免删操作后矩阵里留着点不动的位 by:Leftyer dt:2024-08-06 */
func clearRolePermisByActions(ctx context.Context, actionIds []string) error {
	if len(actionIds) == 0 {
		return nil
	}
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{ActionIdIn: actionIds})
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(list))
	for _, rp := range list {
		ids = append(ids, rp.Id)
	}
	if len(ids) == 0 {
		return nil
	}
	return repo.BatchRemove(ctx, ids)
}
