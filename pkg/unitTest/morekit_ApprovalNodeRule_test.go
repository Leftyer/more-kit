/** morekit_ApprovalNodeRule_test.go 审批节点配置自洽校验：审批方式与 id 集合必须对得上 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestAddNodeRejectsMismatchedApproverType 审批方式为组织却只配人员，必须被拒，否则 ResolveApprovers 解析为空 by:Leftyer dt:2024-08-06 */
func TestAddNodeRejectsMismatchedApproverType(t *testing.T) {
	withBizServiceDB(t)
	ctx := context.Background()
	flowId := kitSeedApprovalFlow(t, ctx, `审批方式校验链`)
	res := morekit.ManBizApprovalFlowNodeService().AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `部门审批`, NodeId: `node_2`, NodeType: 2, ApproverType: 1, UserIds: `u1`})
	if res.Code == 1 {
		t.Fatal(`审批方式为组织但只配人员，应被拒绝`)
	}
	if !strings.Contains(res.Message, `组织`) {
		t.Fatalf(`错误文案应点明缺组织，实际 %s`, res.Message)
	}
}

/** TestEditNodeRejectsApproveWithoutApprover 发起节点改成审批节点、又没配任何审批人时必须被拒 by:Leftyer dt:2024-08-06 */
func TestEditNodeRejectsApproveWithoutApprover(t *testing.T) {
	withBizServiceDB(t)
	ctx := context.Background()
	flowId := kitSeedApprovalFlow(t, ctx, `节点改类型链`)
	svc := morekit.ManBizApprovalFlowNodeService()
	if res := svc.AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `发起`, NodeId: `node_1`, NodeType: 1}); res.Code != 1 {
		t.Fatalf(`新增发起节点失败: %s`, res.Message)
	}
	list, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查节点失败: err=%v len=%d`, err, len(list))
	}
	res := svc.EditBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{Id: list[0].Id, NodeName: `部门审批`, NodeType: 2, ApproverType: 3})
	if res.Code == 1 {
		t.Fatal(`混合审批方式未配组织与人员，应被拒绝`)
	}
}

/** TestAddNodeRejectsUnknownFlow 挂在不存在的审批链上写节点必须被拒，避免产生永远解析不到的孤儿节点 by:Leftyer dt:2024-08-06 */
func TestAddNodeRejectsUnknownFlow(t *testing.T) {
	withBizServiceDB(t)
	res := morekit.ManBizApprovalFlowNodeService().AddBizApprovalFlowNode(context.Background(), kitrepository.BizApprovalFlowNodeDto{FlowId: `no-such-flow`, NodeName: `部门审批`, NodeId: `node_2`, NodeType: 2, ApproverType: 2, UserIds: `u1`})
	if res.Code == 1 {
		t.Fatal(`审批链不存在时应拒绝新增节点`)
	}
	if !strings.Contains(res.Message, `审批链不存在`) {
		t.Fatalf(`错误文案应点明审批链不存在，实际 %s`, res.Message)
	}
}

/** TestEditNodeClearsStaleSideIds 审批方式由混合改成人员后，组织侧残留 id 必须被清掉，否则组织成员仍会被算成审批人 by:Leftyer dt:2026-12-06 */
func TestEditNodeClearsStaleSideIds(t *testing.T) {
	withBizServiceDB(t)
	ctx := context.Background()
	flowId := kitSeedApprovalFlow(t, ctx, `审批方式归一链`)
	svc := morekit.ManBizApprovalFlowNodeService()
	if res := svc.AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `主管审批`, NodeId: `node_2`, NodeType: 2, ApproverType: 3, OrgIds: `org1`, UserIds: `u1`}); res.Code != 1 {
		t.Fatalf(`新增混合节点失败: %s`, res.Message)
	}
	list, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查节点失败: err=%v len=%d`, err, len(list))
	}
	if res := svc.EditBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{Id: list[0].Id, NodeName: `主管审批`, ApproverType: 2}); res.Code != 1 {
		t.Fatalf(`改成人员审批失败: %s`, res.Message)
	}
	node, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalFlowNodeDto{Id: list[0].Id})
	if err != nil {
		t.Fatalf(`回查节点失败: %v`, err)
	}
	if node.OrgIds != `` {
		t.Fatalf(`人员审批方式下组织侧应被清空，实际 %s`, node.OrgIds)
	}
	if node.UserIds != `u1` {
		t.Fatalf(`人员侧应保留 u1，实际 %s`, node.UserIds)
	}
}

/** TestSaveFlowRejectsMixedNodeWithoutBothSides 整链保存时混合节点缺一侧也要在事务内被拒 by:Leftyer dt:2024-08-06 */
func TestSaveFlowRejectsMixedNodeWithoutBothSides(t *testing.T) {
	withBizServiceDB(t)
	ctx := context.Background()
	res := morekit.ManBizApprovalFlowService().SaveApprovalFlow(ctx, kitrepository.BizApprovalFlowDto{FlowName: `混合缺侧链`, OrgId: `org1`, BizType: 1, FlowType: 1}, []kitrepository.BizApprovalFlowNodeDto{{NodeName: `部门审批`, NodeType: 2, ApproverType: 3, OrgIds: `org1`}})
	if res.Code == 1 {
		t.Fatal(`混合审批方式只配组织，应被拒绝`)
	}
	if !strings.Contains(res.Message, `混合`) {
		t.Fatalf(`错误文案应点明混合方式，实际 %s`, res.Message)
	}
	if list, err := kitrepository.BizApprovalFlowRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowDto{FlowName: `混合缺侧链`}); err != nil || len(list) != 0 {
		t.Fatalf(`校验失败应整链回滚，实际 err=%v len=%d`, err, len(list))
	}
}
