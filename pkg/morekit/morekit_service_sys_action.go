/* morekit_service_sys_action.go 权限位（操作点）服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"
	"fmt"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* service_sys_action.go : IAM action/permission-bit domain service (bitmask + group aggregation) by:Leftyer
   dt:2026-10-14 */

/* SysActionService : action-bit service wrapper by:Leftyer dt:2026-10-14 */
type SysActionService struct{}

/* ManSysActionService : constructor by:Leftyer dt:2026-10-14 */
func ManSysActionService() *SysActionService { return &SysActionService{} }

/* GetSysActionSingle : delegates to generic crudGetSingle by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionSingle(
	ctx context.Context, query kitrepository.SysActionQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/* GetSysActionList : default sortorder asc (legacy colname, no underscore). by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionList(
	ctx context.Context, query kitrepository.SysActionQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作", "sortorder", orderAsc,
	)
}

/* GetSysActionCount : total-only by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionCount(
	ctx context.Context, query kitrepository.SysActionQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/* GetSysActionPage : paged action list by:Leftyer dt:2026-10-14 */
func (s *SysActionService) GetSysActionPage(
	ctx context.Context, query kitrepository.SysActionQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), query, "操作")
}

/*
 * GetSysActionGrouped: (ResourceType,GroupType) composite key aggregation.
 * SortField raw SQL literal 'grouptype,sortorder' (legacy colnames, do not rename).
 * This is the ONLY non-generic list shape in Action domain.
 * by:Leftyer dt:2026-10-14
 */
func (s *SysActionService) GetSysActionGrouped(
	ctx context.Context, query kitrepository.SysActionQuery,
) kitutility.APIResult {
	dto := kitmapper.MapperSingle[kitrepository.SysActionQuery, kitrepository.SysActionDto](query)
	dto.SortField = `grouptype,sortorder`
	dto.SortType = orderAsc
	list, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, dto)
	if err != nil {
		return fail("获取操作列表失败：" + err.Error())
	}
	all := kitmapper.MapperBatch[*kitrepository.SysAction, kitrepository.SysActionDto](list)
	type groupItem struct {
		ResourceType int                          `json:"resourceType"`
		GroupType    int                          `json:"groupType"`
		Items        []kitrepository.SysActionDto `json:"items"`
	}
	groupMap := make(map[string]*groupItem)
	var groups []*groupItem
	for _, a := range all {
		key := fmt.Sprintf("%d_%d", a.ResourceType, a.GroupType)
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

/*
 * AddSysAction:
 * uniqueness scope = (ActCode, ResourceType, GroupType).
 * BitFlag auto-walk: 1<<n via item.BitFlag*2. SortOrder auto-increment.
 * NOTE: bitmath lives in service layer, NOT in repo. 使用内置 max 计算排序号。
 * by:Leftyer dt:2026-10-14
 */
func (s *SysActionService) AddSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	/* dup-check under same resource+group */
	list, err := repo.GetList(
		ctx,
		kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("同资源类型及同分组下，操作编码已存在，不能重复添加")
	}

	/* 位值取同组最大值的 2 倍，保证新操作的权限位不与既有位重叠，排序号顺延 */
	group, err := repo.GetList(
		ctx, kitrepository.SysActionDto{GroupType: dto.GroupType, ResourceType: dto.ResourceType},
	)
	if err != nil {
		return fail("计算操作权限位失败：" + err.Error())
	}
	dto.BitFlag, dto.SortOrder = 1, 1
	for _, item := range group {
		dto.BitFlag = max(dto.BitFlag, item.BitFlag*2)
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Add(ctx, act); err != nil {
		return fail("新增操作失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act),
	}
}

/* EditSysAction: zero-value fill from oldAct; re-check uniqueness only if key dims changed by:Leftyer dt:2026-10-14 */
func (s *SysActionService) EditSysAction(ctx context.Context, dto kitrepository.SysActionDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("操作ID不能为空")
	}
	if dto.ActCode == "" {
		return fail("操作编码不能为空")
	}
	if dto.ActName == "" {
		return fail("操作名称不能为空")
	}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)

	oldAct, err := repo.GetSingle(ctx, kitrepository.SysActionDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该操作")
		}
		return fail("查询操作失败：" + err.Error())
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
		list, err := repo.GetList(
			ctx,
			kitrepository.SysActionDto{ActCode: dto.ActCode, ResourceType: dto.ResourceType, GroupType: dto.GroupType},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("同资源类型及同分组下，操作编码已存在，不能重复")
		}
	}

	act := kitmapper.MapperSingle[kitrepository.SysActionDto, *kitrepository.SysAction](dto)
	if err := repo.Edit(ctx, act); err != nil {
		return fail("编辑操作失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysAction, kitrepository.SysActionDto](act),
	}
}

/* RemoveSysAction : soft-delete by:Leftyer dt:2026-10-14 */
func (s *SysActionService) RemoveSysAction(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), id, "操作")
}

/* BatchRemoveSysAction : soft-delete batch by:Leftyer dt:2026-10-14 */
func (s *SysActionService) BatchRemoveSysAction(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysActionRepo(kitrepository.DBManager), ids, "操作")
}
