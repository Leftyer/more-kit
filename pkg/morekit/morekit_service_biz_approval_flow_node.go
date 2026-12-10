/** morekit_service_biz_approval_flow_node.go 审批流节点服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** BizApprovalFlowNodeService 审批流节点服务 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowNodeService struct{}

/** ManBizApprovalFlowNodeService 构造函数 by:Leftyer dt:2024-08-06 */
func ManBizApprovalFlowNodeService() *BizApprovalFlowNodeService {
	return &BizApprovalFlowNodeService{}
}

/** GetBizApprovalFlowNodeSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeSingle(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalFlowNode,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/** GetBizApprovalFlowNodeList 列表查询，按 sort_order 升序（库里是历史下划线列名） by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeList(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(
		ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query,
		entityApprovalFlowNode, `sort_order`, orderAsc,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		},
	)
}

/** GetBizApprovalFlowNodeCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodeCount(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), query, entityApprovalFlowNode)
}

/** GetBizApprovalFlowNodePage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) GetBizApprovalFlowNodePage(ctx context.Context, query kitrepository.BizApprovalFlowNodeQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalFlowNode,
		func(items []*kitrepository.BizApprovalFlowNodeDto) {
			kitrepository.BizApprovalFlowNodeEnrichInfo(ctx, items)
		})
}

/** AddBizApprovalFlowNode 新增节点：流程号与节点号组合查重，排序号自增，校验节点类型 2 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) AddBizApprovalFlowNode(ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	if dto.FlowId == `` {
		return fail(`审批链ID不能为空`)
	}
	if dto.NodeName == `` {
		return fail(`节点名称不能为空`)
	}
	if dto.NodeId == `` {
		return fail(`节点标识不能为空`)
	}
	if dto.NodeType <= 0 {
		return fail(`节点类型不能为空`)
	}
	if dto.NodeType == nodeTypeApprove && dto.ApproverType <= 0 {
		return fail(`审批节点必须选择审批方式（组织/人员/混合）`)
	}
	if err := checkApprovalNode(dto.NodeName, dto.NodeType, dto.ApproverType, dto.OrgIds, dto.UserIds); err != nil {
		return fail(err.Error())
	}
	dto.OrgIds, dto.UserIds = normalizeApprovalNodeIds(dto.NodeType, dto.ApproverType, dto.OrgIds, dto.UserIds)
	if _, err := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager).GetSingle(
		ctx, kitrepository.BizApprovalFlowDto{Id: dto.FlowId},
	); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`审批链不存在：` + dto.FlowId)
		}
		return fail(`查询审批链失败：` + err.Error())
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`该审批链下已存在相同节点标识，不能重复添加`)
	}

	dto.SortOrder = 1
	siblings, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId})
	if err != nil {
		return fail(`获取节点排序失败：` + err.Error())
	}
	for _, item := range siblings {
		dto.SortOrder = max(dto.SortOrder, item.SortOrder+1)
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	node.Operator = kitrepository.CurrentOperatorID(ctx)
	if err := repo.Add(ctx, node); err != nil {
		return fail(`新增审批链节点失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node)}
}

/** EditBizApprovalFlowNode 编辑节点：7 个维度零值回填（含流程号、节点号），查重排除自身 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) EditBizApprovalFlowNode(ctx context.Context, dto kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`节点ID不能为空`)
	}
	if dto.NodeName == `` {
		return fail(`节点名称不能为空`)
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	oldNode, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowNodeDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批链节点`)
		}
		return fail(`查询审批链节点失败：` + err.Error())
	}

	if dto.FlowId == `` {
		dto.FlowId = oldNode.FlowId
	}
	if dto.NodeId == `` {
		dto.NodeId = oldNode.NodeId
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
	if dto.OrgIds == `` {
		dto.OrgIds = oldNode.OrgIds
	}
	if dto.UserIds == `` {
		dto.UserIds = oldNode.UserIds
	}
	if dto.Operator == `` {
		dto.Operator = oldNode.Operator
	}
	if err := checkApprovalNode(dto.NodeName, dto.NodeType, dto.ApproverType, dto.OrgIds, dto.UserIds); err != nil {
		return fail(err.Error())
	}
	dto.OrgIds, dto.UserIds = normalizeApprovalNodeIds(dto.NodeType, dto.ApproverType, dto.OrgIds, dto.UserIds)
	if dto.FlowId != oldNode.FlowId {
		if _, err := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager).GetSingle(
			ctx, kitrepository.BizApprovalFlowDto{Id: dto.FlowId},
		); err != nil {
			if errors.Is(err, kitrepository.ErrRecordNotFound) {
				return fail(`审批链不存在：` + dto.FlowId)
			}
			return fail(`查询审批链失败：` + err.Error())
		}
	}

	list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: dto.FlowId, NodeId: dto.NodeId})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	for _, e := range list {
		if e.Id != dto.Id {
			return fail(`该审批链下已存在相同节点标识，不能重复`)
		}
	}

	node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](dto)
	if err := repo.Edit(ctx, node); err != nil {
		return fail(`编辑审批链节点失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlowNode, kitrepository.BizApprovalFlowNodeDto](node)}
}

/** RemoveBizApprovalFlowNode 软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) RemoveBizApprovalFlowNode(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudRemove(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), id, entityApprovalFlowNode)
}

/** BatchRemoveBizApprovalFlowNode 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowNodeService) BatchRemoveBizApprovalFlowNode(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudBatchRemove(ctx, kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager), ids, entityApprovalFlowNode)
}
