/* morekit_service_biz_approval_flow_node.go 审批流节点服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* ========================== service_biz_approval_flow_node.go : flow-node leaf ==========================
   by:Leftyer dt:2026-10-14 */

/* BizApprovalFlowNodeService by:Leftyer dt:2026-10-14 */
type BizApprovalFlowNodeService struct{}

/* ManBizApprovalFlowNodeService : constructor by:Leftyer dt:2026-10-14 */
func ManBizApprovalFlowNodeService() *BizApprovalFlowNodeService {
	return &BizApprovalFlowNodeService{}
}

/* GetBizApprovalFlowNodeSingle by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeSingle(
	ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalFlowNode,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/* GetBizApprovalFlowNodeList : sort_order asc (legacy snake_case colname in DB) by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeList(
	ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query,
		entityApprovalFlowNode, "sort_order", orderAsc,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		},
	)
}

/* GetBizApprovalFlowNodeCount by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeCount(
	ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(
		ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, entityApprovalFlowNode,
	)
}

/* GetBizApprovalFlowNodePage by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodePage(
	ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery,
) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalFlowNode,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/* AddBizApprovalFlowNode : (FlowId,NodeId) dup; auto SortOrder; NodeType=2 guard by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) AddBizApprovalFlowNode(
	ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto,
) kitutility.APIResult {
	if dto.FlowId == "" {
		return fail("审批链ID不能为空")
	}
	if dto.NodeName == "" {
		return fail("节点名称不能为空")
	}
	if dto.NodeId == "" {
		return fail("节点标识不能为空")
	}
	if dto.NodeType <= 0 {
		return fail("节点类型不能为空")
	}
	if dto.NodeType == 2 {
		if dto.ApproverType <= 0 {
			return fail("审批节点必须选择审批方式（组织/人员/混合）")
		}
		if dto.OrgIds == "" && dto.UserIds == "" {
			return fail("审批节点至少需要配置一个组织或人员")
		}
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	list, err := repo.GetList(
		ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId},
	)
	if err != nil {
		return fail("校验list失败：" + err.Error())
	}
	if len(list) > 0 {
		return fail("该审批链下已存在相同节点标识，不能重复添加")
	}

	dto.SortOrder = 1
	if list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId}); err == nil {
		for _, item := range list {
			dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
		}
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	node.Operator = kitrepository.GetCurrentUserInfo().Id
	if err := repo.Add(ctx, node); err != nil {
		return fail("新增审批链节点失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node),
	}
}

/* EditBizApprovalFlowNode : zero-fill 5 dims; re-dup on (FlowId,NodeId) change by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) EditBizApprovalFlowNode(
	ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto,
) kitutility.APIResult {
	if dto.Id == "" {
		return fail("节点ID不能为空")
	}
	if dto.NodeName == "" {
		return fail("节点名称不能为空")
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	oldNode, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowNodeDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该审批链节点")
		}
		return fail("查询审批链节点失败：" + err.Error())
	}

	if dto.NodeType == 0 {
		dto.NodeType = oldNode.NodeType
	}
	if dto.SortOrder == 0 {
		dto.SortOrder = oldNode.SortOrder
	}
	if dto.ApproverType == 0 {
		dto.ApproverType = oldNode.ApproverType
	}
	if dto.OrgIds == "" {
		dto.OrgIds = oldNode.OrgIds
	}
	if dto.UserIds == "" {
		dto.UserIds = oldNode.UserIds
	}
	if dto.Operator == "" {
		dto.Operator = oldNode.Operator
	}

	if dto.FlowId != oldNode.FlowId || dto.NodeId != oldNode.NodeId {
		list, err := repo.GetList(
			ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId},
		)
		if err != nil {
			return fail("校验list失败：" + err.Error())
		}
		if len(list) > 0 {
			return fail("该审批链下已存在相同节点标识，不能重复")
		}
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	if err := repo.Edit(ctx, node); err != nil {
		return fail("编辑审批链节点失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node),
	}
}

/* RemoveBizApprovalFlowNode by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) RemoveBizApprovalFlowNode(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(
		ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), id, entityApprovalFlowNode,
	)
}

/* BatchRemoveBizApprovalFlowNode by:Leftyer dt:2026-10-14 */
func (s *BizApprovalFlowNodeService) BatchRemoveBizApprovalFlowNode(
	ctx context.Context, ids []string,
) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(
		ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), ids, entityApprovalFlowNode,
	)
}
