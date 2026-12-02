/* morekit_service_biz_approval_flow.go 审批流与节点替换服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_biz_approval_flow.go : flow + node replace engine + approver resolver
   ========================== by:Leftyer dt:2026-10-14 */

/* BizApprovalFlowService by:Leftyer dt:2026-10-14 */
type BizApprovalFlowService struct{}

/* ManBizApprovalFlowService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalFlowService() *BizApprovalFlowService {
	return &BizApprovalFlowService{}
}

/* GetBizApprovalFlowSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowSingle(
	ctx context.Context, query kitrepository.BizApprovalFlowQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalFlow,
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* GetBizApprovalFlowList by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowList(
	ctx context.Context, query kitrepository.BizApprovalFlowQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetList(ctx, repo, query, entityApprovalFlow, "", "",
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* GetBizApprovalFlowCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowCount(
	ctx context.Context, query kitrepository.BizApprovalFlowQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetCount(ctx, repo, query, entityApprovalFlow)
}

/* GetBizApprovalFlowPage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) GetBizApprovalFlowPage(
	ctx context.Context, query kitrepository.BizApprovalFlowQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalFlow,
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/* AddBizApprovalFlow : (FlowName,OrgId) uniqueness, Operator stamp by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) AddBizApprovalFlow(
	ctx context.Context, dto kitrepository.BizApprovalFlowDto,
) kitutility.APIResult {
	if dto.FlowName == "" {
		return fail("审批链名称不能为空")
	}
	if dto.OrgId == "" {
		return fail("组织ID不能为空")
	}
	if dto.BizType <= 0 {
		return fail("业务类型不能为空")
	}
	if dto.FlowType <= 0 {
		return fail("审批链类型不能为空")
	}

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	list, err := repo.GetList(
		ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("该组织下已存在同名审批链，不能重复添加")
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	flow.Operator = kitrepository.GetCurrentUserInfo().Id
	if err := repo.Add(ctx, flow); err != nil {
		return fail("新增审批链失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow),
	}
}

/* EditBizApprovalFlow : zero-fill OrgId/BizType/FlowType/Operator; re-dup on dim change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) EditBizApprovalFlow(
	ctx context.Context, dto kitrepository.BizApprovalFlowDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("审批链ID不能为空")
	}
	if dto.FlowName == "" {
		return fail("审批链名称不能为空")
	}

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	oldFlow, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该审批链")
		}
		return fail("查询审批链失败：" + err.Error())
	}

	if dto.OrgId == "" {
		dto.OrgId = oldFlow.OrgId
	}
	if dto.BizType == 0 {
		dto.BizType = oldFlow.BizType
	}
	if dto.FlowType == 0 {
		dto.FlowType = oldFlow.FlowType
	}
	if dto.Operator == "" {
		dto.Operator = oldFlow.Operator
	}

	if dto.FlowName != oldFlow.FlowName || dto.OrgId != oldFlow.OrgId {
		list, err := repo.GetList(
			ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("该组织下已存在同名审批链，不能重复")
		}
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	if err := repo.Edit(ctx, flow); err != nil {
		return fail("编辑审批链失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow),
	}
}

/* RemoveBizApprovalFlow by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) RemoveBizApprovalFlow(ctx context.Context, id string) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudRemove(ctx, repo, id, entityApprovalFlow)
}

/* BatchRemoveBizApprovalFlow by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowService) BatchRemoveBizApprovalFlow(ctx context.Context, ids []string) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudBatchRemove(ctx, repo, ids, entityApprovalFlow)
}

/*
 * SaveApprovalFlow : upsert flow + wholesale node replace.
 * New: Add flow -> gen flowId. Edit: Edit flow -> soft-del old nodes -> rebuild.
 * NodeType=2 default approval node. nodeId fallback 'node_N'. SortOrder = i+1.
 * 整链在单事务内完成，审计操作人取自 kitrepository.GetCurrentUserInfo().Id。
 * by:Leftyer dt:2026-10-14
 */
func (s *BizApprovalFlowService) SaveApprovalFlow(
	ctx context.Context, flow kitrepository.BizApprovalFlowDto, nodes []kitrepository.BizApprovalFlowNodeDto,
) kitutility.APIResult {
	if flow.FlowName == "" {
		return fail("审批链名称不能为空")
	}
	if flow.OrgId == "" {
		return fail("组织ID不能为空")
	}
	if flow.BizType <= 0 {
		return fail("业务类型不能为空")
	}
	if flow.FlowType <= 0 {
		return fail("审批链类型不能为空")
	}

	flowId := flow.Id
	err := kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		flowRepo := kitrepository.BizApprovalFlowRepo(tx)
		nodeRepo := kitrepository.BizApprovalFlowNodeRepo(tx)

		if flowId == "" {
			list, listErr := flowRepo.GetList(
				ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId},
			)
			if listErr != nil {
				return fmt.Errorf("校验审批链重名失败: %w", listErr)
			}
			if len(list) > 0 {
				return fmt.Errorf("该组织下已存在同名审批链，不能重复添加")
			}
			model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
			model.Operator = kitrepository.GetCurrentUserInfo().Id
			if err := flowRepo.Add(ctx, model); err != nil {
				return fmt.Errorf("新增审批链失败: %w", err)
			}
			flowId = model.Id
		} else {
			oldFlow, getErr := flowRepo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: flow.Id})
			if getErr != nil {
				if errors.Is(getErr, kitrepository.ErrRecordNotFound) {
					return fmt.Errorf("未查询到该审批链")
				}
				return fmt.Errorf("查询审批链失败: %w", getErr)
			}
			if flow.BizType == 0 {
				flow.BizType = oldFlow.BizType
			}
			if flow.FlowType == 0 {
				flow.FlowType = oldFlow.FlowType
			}
			if flow.FlowName != oldFlow.FlowName || flow.OrgId != oldFlow.OrgId {
				list, listErr := flowRepo.GetList(
					ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId},
				)
				if listErr != nil {
					return fmt.Errorf("校验审批链重名失败: %w", listErr)
				}
				if len(list) > 0 {
					return fmt.Errorf("该组织下已存在同名审批链，不能重复")
				}
			}
			model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
			model.Operator = oldFlow.Operator
			if err := flowRepo.Edit(ctx, model); err != nil {
				return fmt.Errorf("编辑审批链失败: %w", err)
			}
		}

		existing, listErr := nodeRepo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
		if listErr != nil {
			return fmt.Errorf("查询旧审批节点失败: %w", listErr)
		}
		if len(existing) > 0 {
			ids := make([]string, 0, len(existing))
			for _, n := range existing {
				ids = append(ids, n.Id)
			}
			if err := nodeRepo.BatchRemove(ctx, ids); err != nil {
				return fmt.Errorf("清除旧审批节点失败: %w", err)
			}
		}

		for i, n := range nodes {
			if n.NodeName == "" {
				return fmt.Errorf("第 %d 个节点名称不能为空", i+1)
			}
			if n.NodeType <= 0 {
				n.NodeType = 2
			}
			if n.NodeType == 2 {
				if n.ApproverType <= 0 {
					return fmt.Errorf("审批节点「%s」必须选择审批方式（组织/人员/混合）", n.NodeName)
				}
				if n.OrgIds == "" && n.UserIds == "" {
					return fmt.Errorf("审批节点「%s」至少需要配置一个组织或人员", n.NodeName)
				}
			}
			node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](n)
			node.FlowId = flowId
			node.SortOrder = i + 1
			if node.NodeId == "" {
				node.NodeId = fmt.Sprintf("node_%d", i+1)
			}
			node.Operator = kitrepository.GetCurrentUserInfo().Id
			if err := nodeRepo.Add(ctx, node); err != nil {
				return fmt.Errorf("保存审批节点「%s」失败: %w", n.NodeName, err)
			}
		}
		return nil
	})
	if err != nil {
		return fail(err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: "保存成功", Data: flowId}
}

/*
 * ResolveApprovers :
 * 1) pick first NodeType=2 by SortOrder, fallback to absolute first node.
 * 2) expand OrgIds via SysUserOrgRole, then append explicit UserIds, dedupe.
 * 3) hydrate via SysUserRepo, strip pwd.
 * by:Leftyer dt:2026-10-14
 */
func (s *BizApprovalFlowService) ResolveApprovers(ctx context.Context, flowId string) kitutility.APIResult {
	if flowId == "" {
		return fail("审批链ID不能为空")
	}
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId},
	)
	if err != nil {
		return fail("查询审批链节点失败：" + err.Error())
	}

	var target, first *kitrepository.BizApprovalFlowNode
	for _, n := range nodes {
		if first == nil || n.SortOrder < first.SortOrder {
			first = n
		}
		if n.NodeType == 2 && (target == nil || n.SortOrder < target.SortOrder) {
			target = n
		}
	}
	if target == nil {
		target = first
	}
	if target == nil {
		return fail("该审批链尚未配置审批节点")
	}

	splitIds := func(s string) []string {
		parts := strings.Split(s, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}

	userIdSet := make(map[string]bool)
	userIds := make([]string, 0)
	appendUser := func(id string) {
		if id != "" && !userIdSet[id] {
			userIdSet[id] = true
			userIds = append(userIds, id)
		}
	}

	if target.OrgIds != "" {
		if rels, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
			ctx, kitrepository.SysUserOrgRoleDto{OrgIdIn: splitIds(target.OrgIds)},
		); err == nil {
			for _, r := range rels {
				appendUser(r.UserId)
			}
		}
	}
	if target.UserIds != "" {
		for _, uid := range splitIds(target.UserIds) {
			appendUser(uid)
		}
	}

	if len(userIds) == 0 {
		return fail("该审批链的审批节点未配置有效的审批人")
	}

	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: userIds})
	if err != nil {
		return fail("查询审批人信息失败：" + err.Error())
	}
	kitrepository.CleanSysUserPwd(users...)
	return kitutility.APIResult{
		Code: 1, Message: "解析成功",
		Data: kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](users),
	}
}
