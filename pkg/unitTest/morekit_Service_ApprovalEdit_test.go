/** morekit_Service_ApprovalEdit_test.go 审批域编辑用例：半截载荷不得清掉业务键 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestEditBizApprovalFlowNodeKeepsKeys 只改节点名称时流程号、节点号必须保留 by:Leftyer dt:2024-08-06 */
func TestEditBizApprovalFlowNodeKeepsKeys(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManBizApprovalFlowNodeService()
	flowId := kitSeedApprovalFlow(t, ctx, `节点编辑流程`)
	if res := svc.AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `发起`, NodeId: `node_1`, NodeType: 1}); res.Code != 1 {
		t.Fatalf(`新增节点失败: %v`, res.Message)
	}

	repo := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查节点失败: err=%v len=%d`, err, len(list))
	}
	id := list[0].Id

	if res := svc.EditBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{Id: id, NodeName: `部门审批`}); res.Code != 1 {
		t.Fatalf(`编辑节点失败: %v`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.BizApprovalFlowNodeDto{Id: id})
	if err != nil {
		t.Fatalf(`回查节点失败: %v`, err)
	}
	if got.FlowId != flowId || got.NodeId != `node_1` || got.NodeName != `部门审批` {
		t.Fatalf(`编辑清掉了业务键: flow=%q node=%q name=%q`, got.FlowId, got.NodeId, got.NodeName)
	}
}

/** kitSeedApprovalFlow 造一条审批链，返回其 id；节点新增现在要求审批链已存在 by:Leftyer dt:2024-08-06 */
func kitSeedApprovalFlow(t *testing.T, ctx context.Context, name string) string {
	t.Helper()
	res := morekit.ManBizApprovalFlowService().AddBizApprovalFlow(ctx, kitrepository.BizApprovalFlowDto{FlowName: name, OrgId: `org1`, BizType: 1, FlowType: 1})
	if res.Code != 1 {
		t.Fatalf(`造审批链失败: %s`, res.Message)
	}
	dto, ok := res.Data.(kitrepository.BizApprovalFlowDto)
	if !ok {
		t.Fatalf(`新增审批链返回类型异常: %T`, res.Data)
	}
	return dto.Id
}

/** TestEditBizApprovalTaskKeepsKeys 只改任务状态时审批号、节点号、审批人必须保留 by:Leftyer dt:2024-08-06 */
func TestEditBizApprovalTaskKeepsKeys(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManBizApprovalTaskService()
	if res := svc.AddBizApprovalTask(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: `ap1`, BizId: `biz1`, NodeId: `node_1`, Approvaler: `u1`}); res.Code != 1 {
		t.Fatalf(`新增待办失败: %v`, res.Message)
	}

	repo := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: `ap1`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查待办失败: err=%v len=%d`, err, len(list))
	}
	id := list[0].Id

	if res := svc.EditBizApprovalTask(ctx, kitrepository.BizApprovalTaskDto{Id: id, TaskStatus: 2}); res.Code != 1 {
		t.Fatalf(`编辑待办失败: %v`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.BizApprovalTaskDto{Id: id})
	if err != nil {
		t.Fatalf(`回查待办失败: %v`, err)
	}
	if got.ApprovalId != `ap1` || got.NodeId != `node_1` || got.Approvaler != `u1` || got.TaskStatus != 2 {
		t.Fatalf(`编辑清掉了业务键: ap=%q node=%q approver=%q status=%d`, got.ApprovalId, got.NodeId, got.Approvaler, got.TaskStatus)
	}
}

/** TestEditBizApprovalRecordKeepsKeys 只改审批意见时业务号、节点号、审批人必须保留 by:Leftyer dt:2024-08-06 */
func TestEditBizApprovalRecordKeepsKeys(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManBizApprovalRecordService()
	if res := svc.AddBizApprovalRecord(ctx, kitrepository.BizApprovalRecordDto{BizId: `biz1`, NodeId: `node_1`, Approvaler: `u1`, ApprovalStatus: 1}); res.Code != 1 {
		t.Fatalf(`新增记录失败: %v`, res.Message)
	}

	repo := kitrepository.BizApprovalRecordRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalRecordDto{BizId: `biz1`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查记录失败: err=%v len=%d`, err, len(list))
	}
	id := list[0].Id

	if res := svc.EditBizApprovalRecord(ctx, kitrepository.BizApprovalRecordDto{Id: id, ApprovalComment: `同意`}); res.Code != 1 {
		t.Fatalf(`编辑记录失败: %v`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.BizApprovalRecordDto{Id: id})
	if err != nil {
		t.Fatalf(`回查记录失败: %v`, err)
	}
	if got.BizId != `biz1` || got.NodeId != `node_1` || got.Approvaler != `u1` || got.ApprovalComment != `同意` {
		t.Fatalf(`编辑清掉了业务键: biz=%q node=%q approver=%q comment=%q`, got.BizId, got.NodeId, got.Approvaler, got.ApprovalComment)
	}
}

/** TestEditBizApprovalKeepsKeys 只改当前节点时业务号、流程号必须保留并仍可推进 by:Leftyer dt:2024-08-06 */
func TestEditBizApprovalKeepsKeys(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManBizApprovalService()
	if res := svc.AddBizApproval(ctx, kitrepository.BizApprovalDto{BizId: `biz1`, FlowId: `flow1`, ApprovalType: 1}); res.Code != 1 {
		t.Fatalf(`新增审批失败: %v`, res.Message)
	}

	repo := kitrepository.BizApprovalRepo(kitrepository.DBManager)
	list, err := repo.GetList(ctx, kitrepository.BizApprovalDto{BizId: `biz1`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查审批失败: err=%v len=%d`, err, len(list))
	}
	id := list[0].Id

	if res := svc.EditBizApproval(ctx, kitrepository.BizApprovalDto{Id: id, CurrentNodeId: `node_2`}); res.Code != 1 {
		t.Fatalf(`编辑审批失败: %v`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.BizApprovalDto{Id: id})
	if err != nil {
		t.Fatalf(`回查审批失败: %v`, err)
	}
	if got.BizId != `biz1` || got.FlowId != `flow1` || got.CurrentNodeId != `node_2` {
		t.Fatalf(`编辑清掉了业务键: biz=%q flow=%q current=%q`, got.BizId, got.FlowId, got.CurrentNodeId)
	}
}
