/** morekit_service_biz_approval_flow.go 审批流与节点替换服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** BizApprovalFlowService 审批流服务 by:Leftyer dt:2024-08-06 */
type BizApprovalFlowService struct{}

/** ManBizApprovalFlowService 构造函数 by:Leftyer dt:2024-08-06 */
func ManBizApprovalFlowService() *BizApprovalFlowService {
	return &BizApprovalFlowService{}
}

/** GetBizApprovalFlowSingle 单条查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) GetBizApprovalFlowSingle(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetSingle(ctx, repo, query, entityApprovalFlow,
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** GetBizApprovalFlowList 列表查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) GetBizApprovalFlowList(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetList(ctx, repo, query, entityApprovalFlow, ``, ``,
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** GetBizApprovalFlowCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) GetBizApprovalFlowCount(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetCount(ctx, repo, query, entityApprovalFlow)
}

/** GetBizApprovalFlowPage 分页查询 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) GetBizApprovalFlowPage(ctx context.Context, query kitrepository.BizApprovalFlowQuery) kitutility.APIResult {
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudGetPage(ctx, repo, query, entityApprovalFlow,
		func(items []*kitrepository.BizApprovalFlowDto) { kitrepository.BizApprovalFlowEnrichInfo(ctx, items) })
}

/** AddBizApprovalFlow 新增流程：流程名与组织组合唯一，自动写入操作人 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) AddBizApprovalFlow(ctx context.Context, dto kitrepository.BizApprovalFlowDto) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeAdd); err != nil {
		return fail(err.Error())
	}
	if dto.FlowName == `` {
		return fail(`审批链名称不能为空`)
	}
	if dto.OrgId == `` {
		return fail(`组织ID不能为空`)
	}
	if dto.BizType <= 0 {
		return fail(`业务类型不能为空`)
	}
	if dto.FlowType <= 0 {
		return fail(`审批链类型不能为空`)
	}

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId})
	if err != nil {
		return fail(`校验list失败：` + err.Error())
	}
	if len(list) > 0 {
		return fail(`该组织下已存在同名审批链，不能重复添加`)
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	flow.Operator = kitrepository.CurrentOperatorID(ctx)
	if err := repo.Add(ctx, flow); err != nil {
		return fail(`新增审批链失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow)}
}

/** EditBizApprovalFlow 编辑流程：组织/业务类型/流程类型/操作人零值回填，维度变了才重查重 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) EditBizApprovalFlow(ctx context.Context, dto kitrepository.BizApprovalFlowDto) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`审批链ID不能为空`)
	}
	if dto.FlowName == `` {
		return fail(`审批链名称不能为空`)
	}

	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	oldFlow, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该审批链`)
		}
		return fail(`查询审批链失败：` + err.Error())
	}

	if dto.OrgId == `` {
		dto.OrgId = oldFlow.OrgId
	}
	if dto.BizType == 0 {
		dto.BizType = oldFlow.BizType
	}
	if dto.FlowType == 0 {
		dto.FlowType = oldFlow.FlowType
	}
	if dto.Operator == `` {
		dto.Operator = oldFlow.Operator
	}

	if dto.FlowName != oldFlow.FlowName || dto.OrgId != oldFlow.OrgId {
		list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: dto.FlowName, OrgId: dto.OrgId})
		if err != nil {
			return fail(`校验list失败：` + err.Error())
		}
		if len(list) > 0 {
			return fail(`该组织下已存在同名审批链，不能重复`)
		}
	}

	flow := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](dto)
	if err := repo.Edit(ctx, flow); err != nil {
		return fail(`编辑审批链失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.BizApprovalFlow, kitrepository.BizApprovalFlowDto](flow)}
}

/** RemoveBizApprovalFlow 软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) RemoveBizApprovalFlow(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudRemove(ctx, repo, id, entityApprovalFlow)
}

/** BatchRemoveBizApprovalFlow 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) BatchRemoveBizApprovalFlow(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `ApprovalFlowView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	repo := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager)
	return kitrepository.CrudBatchRemove(ctx, repo, ids, entityApprovalFlow)
}

/** SaveApprovalFlow 保存流程：流程本身 upsert，节点整体替换 新增走 Add 并生成流程号 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) SaveApprovalFlow(ctx context.Context, flow kitrepository.BizApprovalFlowDto, nodes []kitrepository.BizApprovalFlowNodeDto) kitutility.APIResult {
	act := actCodeEdit
	if flow.Id == `` {
		act = actCodeAdd
	}
	if err := requirePermis(ctx, `ApprovalFlowView`, act); err != nil {
		return fail(err.Error())
	}
	if flow.FlowName == `` {
		return fail(`审批链名称不能为空`)
	}
	if flow.OrgId == `` {
		return fail(`组织ID不能为空`)
	}
	if flow.BizType <= 0 {
		return fail(`业务类型不能为空`)
	}
	if flow.FlowType <= 0 {
		return fail(`审批链类型不能为空`)
	}

	flowId := flow.Id
	err := kitdb.Transact(ctx, kitrepository.DBManager, func(tx kitdb.DBer) error {
		flowRepo := kitrepository.BizApprovalFlowRepo(tx)
		nodeRepo := kitrepository.BizApprovalFlowNodeRepo(tx)

		if flowId == `` {
			list, listErr := flowRepo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId})
			if listErr != nil {
				return fmt.Errorf(`校验审批链重名失败: %w`, listErr)
			}
			if len(list) > 0 {
				return fmt.Errorf(`该组织下已存在同名审批链，不能重复添加`)
			}
			model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
			model.Operator = kitrepository.CurrentOperatorID(ctx)
			if err := flowRepo.Add(ctx, model); err != nil {
				return fmt.Errorf(`新增审批链失败: %w`, err)
			}
			flowId = model.Id
		} else {
			oldFlow, getErr := flowRepo.GetSingle(ctx, kitrepository.BizApprovalFlowDto{Id: flow.Id})
			if getErr != nil {
				if errors.Is(getErr, kitrepository.ErrRecordNotFound) {
					return fmt.Errorf(`未查询到该审批链`)
				}
				return fmt.Errorf(`查询审批链失败: %w`, getErr)
			}
			if flow.BizType == 0 {
				flow.BizType = oldFlow.BizType
			}
			if flow.FlowType == 0 {
				flow.FlowType = oldFlow.FlowType
			}
			if flow.FlowName != oldFlow.FlowName || flow.OrgId != oldFlow.OrgId {
				list, listErr := flowRepo.GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: flow.FlowName, OrgId: flow.OrgId})
				if listErr != nil {
					return fmt.Errorf(`校验审批链重名失败: %w`, listErr)
				}
				if len(list) > 0 {
					return fmt.Errorf(`该组织下已存在同名审批链，不能重复`)
				}
			}
			model := kitmapper.MapperSingle[kitrepository.BizApprovalFlowDto, *kitrepository.BizApprovalFlow](flow)
			model.Operator = oldFlow.Operator
			if err := flowRepo.Edit(ctx, model); err != nil {
				return fmt.Errorf(`编辑审批链失败: %w`, err)
			}
		}

		existing, listErr := nodeRepo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
		if listErr != nil {
			return fmt.Errorf(`查询旧审批节点失败: %w`, listErr)
		}
		if len(existing) > 0 {
			ids := make([]string, 0, len(existing))
			for _, n := range existing {
				ids = append(ids, n.Id)
			}
			if err := nodeRepo.BatchRemove(ctx, ids); err != nil {
				return fmt.Errorf(`清除旧审批节点失败: %w`, err)
			}
		}

		for i, n := range nodes {
			if n.NodeType <= 0 {
				n.NodeType = nodeTypeApprove
			}
			if n.NodeType == nodeTypeApprove && n.ApproverType <= 0 {
				return fmt.Errorf(`第 %d 个节点「%s」必须选择审批方式（组织/人员/混合）`, i+1, n.NodeName)
			}
			if err := checkApprovalNode(n.NodeName, n.NodeType, n.ApproverType, n.OrgIds, n.UserIds); err != nil {
				return fmt.Errorf(`第 %d 个节点%w`, i+1, err)
			}
			n.OrgIds, n.UserIds = normalizeApprovalNodeIds(n.NodeType, n.ApproverType, n.OrgIds, n.UserIds)
			node := kitmapper.MapperSingle[kitrepository.BizApprovalFlowNodeDto, *kitrepository.BizApprovalFlowNode](n)
			node.FlowId = flowId
			node.SortOrder = i + 1
			if node.NodeId == `` {
				node.NodeId = fmt.Sprintf(`node_%d`, i+1)
			}
			node.Operator = kitrepository.CurrentOperatorID(ctx)
			if err := nodeRepo.Add(ctx, node); err != nil {
				return fmt.Errorf(`保存审批节点「%s」失败: %w`, n.NodeName, err)
			}
		}
		return nil
	})
	if err != nil {
		return fail(err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `保存成功`, Data: flowId}
}

/** 审批方式取值，与 biz_approval_flow_node.approver_type 的库注释一致 by:Leftyer dt:2024-08-06 */
const (
	nodeTypeApprove   = 2
	approverTypeOrg   = 1
	approverTypeUser  = 2
	approverTypeMixed = 3
)

/** checkApprovalNode 审批节点配置自洽校验 by:Leftyer dt:2024-08-06 */
func checkApprovalNode(name string, nodeType, approverType int, orgIds, userIds string) error {
	if name == `` {
		return fmt.Errorf(`名称不能为空`)
	}
	if nodeType != nodeTypeApprove {
		return nil
	}
	switch approverType {
	case approverTypeOrg:
		if orgIds == `` {
			return fmt.Errorf(`「%s」审批方式为组织，必须配置组织`, name)
		}
	case approverTypeUser:
		if userIds == `` {
			return fmt.Errorf(`「%s」审批方式为人员，必须配置人员`, name)
		}
	case approverTypeMixed:
		if orgIds == `` || userIds == `` {
			return fmt.Errorf(`「%s」审批方式为混合，必须同时配置组织与人员`, name)
		}
	case 0:
		if orgIds == `` && userIds == `` {
			return fmt.Errorf(`「%s」至少需要配置一个组织或人员`, name)
		}
	default:
		return fmt.Errorf(`「%s」审批方式只能是 1 组织 / 2 人员 / 3 混合`, name)
	}
	return nil
}

/** normalizeApprovalNodeIds 落库前按审批方式归一 id 集合：组织型只留组织、人员型只留人员、混合与 0 原样保留，杜绝残留侧 id 污染审批人解析 by:Leftyer dt:2024-08-06 */
func normalizeApprovalNodeIds(nodeType, approverType int, orgIds, userIds string) (string, string) {
	if nodeType != nodeTypeApprove {
		return orgIds, userIds
	}
	switch approverType {
	case approverTypeOrg:
		return orgIds, ``
	case approverTypeUser:
		return ``, userIds
	}
	return orgIds, userIds
}

/** ResolveApprovers 解析审批人： 1) 按排序号取第一个审批节点（类型 2），没有就取第一个节点 2) 按节点审批方式取值：1=组织展开绑定用户，2=只取显式人员，3=两侧合并，0（历史数据）两侧都取 3) 去重后经用户仓储补齐信息，返回前清除口令字段 注意：必须按 approver_type 过滤，否则节点里残留的另一侧 id 会把范围外的用户算成审批人 by:Leftyer dt:2024-08-06 */
func (s *BizApprovalFlowService) ResolveApprovers(ctx context.Context, flowId string) kitutility.APIResult {
	if flowId == `` {
		return fail(`审批链ID不能为空`)
	}
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil {
		return fail(`查询审批链节点失败：` + err.Error())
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
		return fail(`该审批链尚未配置审批节点`)
	}

	splitIds := func(s string) []string {
		parts := strings.Split(s, `,`)
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != `` {
				out = append(out, p)
			}
		}
		return out
	}

	userIdSet := make(map[string]bool)
	userIds := make([]string, 0)
	appendUser := func(id string) {
		if id != `` && !userIdSet[id] {
			userIdSet[id] = true
			userIds = append(userIds, id)
		}
	}

	if target.OrgIds != `` && target.ApproverType != approverTypeUser {
		rels, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgIdIn: splitIds(target.OrgIds)})
		if err != nil {
			return fail(`展开组织审批人失败：` + err.Error())
		}
		for _, r := range rels {
			appendUser(r.UserId)
		}
	}
	if target.UserIds != `` && target.ApproverType != approverTypeOrg {
		for _, uid := range splitIds(target.UserIds) {
			appendUser(uid)
		}
	}

	if len(userIds) == 0 {
		return fail(`该审批链的审批节点未配置有效的审批人`)
	}

	users, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{IdIn: userIds})
	if err != nil {
		return fail(`查询审批人信息失败：` + err.Error())
	}
	kitrepository.CleanSysUserPwd(users...)
	return kitutility.APIResult{Code: 1, Message: `解析成功`, Data: kitmapper.MapperBatch[*kitrepository.SysUser, kitrepository.SysUserDto](users)}
}

/** morekit_service_biz_approval_flow_node.go 审批流节点服务门面 by:Leftyer dt:2024-08-06 */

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
