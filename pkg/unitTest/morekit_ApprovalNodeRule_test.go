/** morekit_ApprovalNodeRule_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestPruneApprovalMenusRemovesRows 开关从开改成关后，库里残留的审批菜单与角色授权都要被清掉 by:Leftyer dt:2024-08-06 */
func TestPruneApprovalMenusRemovesRows(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openSchemaDB(t)
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	if err := morekit.SeedApprovalMenus(ctx, db); err != nil {
		t.Fatalf(`播种审批菜单失败: %v`, err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO sys_role_permis (id, ctime, utime, isdeleted, remark, roleid, menuid, resourcetype, actionid, datascope) VALUES ('prune-case', '2024-08-06 10:00:00', '2024-08-06 10:00:00', 0, '', 'r', '01a3c0d1-2200-7c33-9f44-5a6b7c8d9e01', 1, 'a', 0)`); err != nil {
		t.Fatalf(`写入角色授权失败: %v`, err)
	}

	var menus int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_category WHERE tag = 'moreApproval'`).Scan(&menus); err != nil || menus != 1 {
		t.Fatalf(`播种后应有一条审批中心菜单: %d err=%v`, menus, err)
	}

	if err := morekit.PruneApprovalMenus(ctx, db); err != nil {
		t.Fatalf(`清理失败: %v`, err)
	}
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_category WHERE tag IN ('moreApproval', 'ApprovalFlowView', 'ApprovalTaskView', 'ApprovalRecordView')`).Scan(&menus); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if menus != 0 {
		t.Fatalf(`审批菜单应被清空，实际剩 %d 条`, menus)
	}

	var permis int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_role_permis WHERE menuid = '01a3c0d1-2200-7c33-9f44-5a6b7c8d9e01'`).Scan(&permis); err != nil {
		t.Fatalf(`统计授权失败: %v`, err)
	}
	if permis != 0 {
		t.Fatalf(`审批菜单的角色授权应被清空，实际剩 %d 条`, permis)
	}

	/** 幂等：再跑一次不报错，且不会把非审批菜单带走 by:Leftyer dt:2024-08-06 */
	if err := morekit.PruneApprovalMenus(ctx, db); err != nil {
		t.Fatalf(`重复清理应幂等: %v`, err)
	}
	var rest int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_category`).Scan(&rest); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if rest != 0 {
		t.Fatalf(`本用例只种了审批菜单，清理后应为空，实际剩 %d 条`, rest)
	}
}

/** TestAddNodeRejectsMismatchedApproverType 审批方式为组织却只配人员，必须被拒，否则 ResolveApprovers 解析为空 by:Leftyer dt:2024-08-06 */
func TestAddNodeRejectsMismatchedApproverType(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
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
	ctx := kitrepository.SystemContext(context.Background())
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
	res := morekit.ManBizApprovalFlowNodeService().AddBizApprovalFlowNode(kitrepository.SystemContext(context.Background()), kitrepository.BizApprovalFlowNodeDto{FlowId: `no-such-flow`, NodeName: `部门审批`, NodeId: `node_2`, NodeType: 2, ApproverType: 2, UserIds: `u1`})
	if res.Code == 1 {
		t.Fatal(`审批链不存在时应拒绝新增节点`)
	}
	if !strings.Contains(res.Message, `审批链不存在`) {
		t.Fatalf(`错误文案应点明审批链不存在，实际 %s`, res.Message)
	}
}

/** TestEditNodeClearsStaleSideIds 审批方式由混合改成人员后，组织侧残留 id 必须被清掉，否则组织成员仍会被算成审批人 by:Leftyer dt:2024-08-06 */
func TestEditNodeClearsStaleSideIds(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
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

/** kitAsUser 临时切换当前操作人，用例结束还原 by:Leftyer dt:2024-08-06 */
func kitAsUser(t *testing.T, id string) {
	t.Helper()
	prev := kitrepository.GetCurrentUserInfo()
	user := kitrepository.SysUserQuery{Id: id}
	kitrepository.SetCurrentUserInfo(&user)
	t.Cleanup(func() { kitrepository.SetCurrentUserInfo(prev) })
}

/** kitWithApproval 打开审批开关建库，用例结束还原开关 by:Leftyer dt:2024-08-06 */
func kitWithApproval(t *testing.T) {
	t.Helper()
	withBizServiceDB(t)
	prev := morekit.ApprovalEnabled()
	morekit.SetFeatureFlags(morekit.EnableShare, true)
	t.Cleanup(func() { morekit.SetFeatureFlags(morekit.EnableShare, prev) })
}

/** TestLoadApprovalSwitchKeepsShare 热重载只改审批位，宿主已开的共享位不能被抹成 false by:Leftyer dt:2024-08-06 */
func TestLoadApprovalSwitchKeepsShare(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := withBizServiceDB(t)
	prevShare, prevApproval := morekit.EnableShare, morekit.ApprovalEnabled()
	t.Cleanup(func() { morekit.SetFeatureFlags(prevShare, prevApproval) })
	for _, share := range []bool{true, false} {
		morekit.SetFeatureFlags(share, !share)
		if err := morekit.LoadApprovalSwitch(ctx, db); err != nil {
			t.Fatalf(`LoadApprovalSwitch 失败: %v`, err)
		}
		if morekit.EnableShare != share {
			t.Fatalf(`share=%v 被重载改成 %v`, share, morekit.EnableShare)
		}
		if morekit.ApprovalEnabled() {
			t.Fatalf(`字典未开审批时审批位应为 false，share=%v`, share)
		}
	}
}

/** kitSeedTwoStepFlow 建两条审批节点的链，返回链 id by:Leftyer dt:2024-08-06 */
func kitSeedTwoStepFlow(t *testing.T, ctx context.Context, name, first, second string) string {
	t.Helper()
	flowId := kitSeedApprovalFlow(t, ctx, name)
	nodeSvc := morekit.ManBizApprovalFlowNodeService()
	if res := nodeSvc.AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `发起`, NodeId: `node_1`, NodeType: 1}); res.Code != 1 {
		t.Fatalf(`新增发起节点失败: %s`, res.Message)
	}
	for i, uid := range []string{first, second} {
		dto := kitrepository.BizApprovalFlowNodeDto{FlowId: flowId, NodeName: `审批` + uid, NodeId: `node_` + uid, NodeType: 2, ApproverType: 2, UserIds: uid}
		if res := nodeSvc.AddBizApprovalFlowNode(ctx, dto); res.Code != 1 {
			t.Fatalf(`新增第 %d 个审批节点失败: %s`, i+2, res.Message)
		}
	}
	return flowId
}

/** kitTaskIdOf 取指定审批人在某节点上的待办 id by:Leftyer dt:2024-08-06 */
func kitTaskIdOf(t *testing.T, ctx context.Context, approvalId, approver string) string {
	t.Helper()
	list, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approvalId, Approvaler: approver, TaskStatus: 1})
	if err != nil {
		t.Fatalf(`查待办失败: %v`, err)
	}
	if len(list) != 1 {
		t.Fatalf(`%s 应恰有 1 条待办，实际 %d`, approver, len(list))
	}
	return list[0].Id
}

/** TestApprovalFlowSubmitApprovePass 两级审批全链路：提交生成待办→一级通过流转→二级通过整体通过 by:Leftyer dt:2024-08-06 */
func TestApprovalFlowSubmitApprovePass(t *testing.T) {
	kitWithApproval(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedTwoStepFlow(t, ctx, `两级审批链`, `uA`, `uB`)
	kitAsUser(t, `uS`)
	res := morekit.ManBizApprovalService().SubmitBizApproval(ctx, `biz-pass`, 1)
	if res.Code != 1 {
		t.Fatalf(`提交审批失败: %s`, res.Message)
	}
	data, ok := res.Data.(map[string]any)
	if !ok {
		t.Fatalf(`提交返回类型异常: %T`, res.Data)
	}
	approvalId, _ := data[`approvalId`].(string)
	if approvalId == `` {
		t.Fatal(`提交未返回审批实例ID`)
	}
	if again := morekit.ManBizApprovalService().SubmitBizApproval(ctx, `biz-pass`, 1); again.Code == 1 {
		t.Fatal(`同一业务重复提交应被拒绝`)
	}

	kitAsUser(t, `uA`)
	if res := morekit.ManBizApprovalService().ApproveBizApprovalTask(ctx, kitTaskIdOf(t, ctx, approvalId, `uA`), true, `一级同意`); res.Code != 1 {
		t.Fatalf(`一级审批失败: %s`, res.Message)
	}
	approval, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalDto{Id: approvalId})
	if err != nil {
		t.Fatalf(`回查审批实例失败: %v`, err)
	}
	nodes, err := kitrepository.BizApprovalFlowNodeRepo(kitrepository.DBManager).GetList(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: approval.FlowId})
	if err != nil {
		t.Fatalf(`查节点失败: %v`, err)
	}
	if len(nodes) != 3 || approval.CurrentNodeId != nodes[2].Id {
		t.Fatalf(`一级通过后应流转到第二个审批节点，实际 %s`, approval.CurrentNodeId)
	}

	kitAsUser(t, `uB`)
	if res := morekit.ManBizApprovalService().ApproveBizApprovalTask(ctx, kitTaskIdOf(t, ctx, approvalId, `uB`), true, `二级同意`); res.Code != 1 {
		t.Fatalf(`二级审批失败: %s`, res.Message)
	}
	approval, err = kitrepository.BizApprovalRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalDto{Id: approvalId})
	if err != nil {
		t.Fatalf(`回查审批实例失败: %v`, err)
	}
	if approval.ApprovalStatus != 2 || approval.BizResultStatus != 2 {
		t.Fatalf(`两级通过后实例应为已通过，实际 status=%d result=%d`, approval.ApprovalStatus, approval.BizResultStatus)
	}
	todo, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetCount(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approvalId, TaskStatus: 1})
	if err != nil {
		t.Fatalf(`统计待办失败: %v`, err)
	}
	if todo != 0 {
		t.Fatalf(`审批结束后不应残留待办，实际 %d`, todo)
	}
}

/** TestApprovalFlowRejectEndsInstance 一级驳回即终结实例，二级待办不得再生成 by:Leftyer dt:2024-08-06 */
func TestApprovalFlowRejectEndsInstance(t *testing.T) {
	kitWithApproval(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedTwoStepFlow(t, ctx, `驳回终结链`, `uA`, `uB`)
	kitAsUser(t, `uS`)
	res := morekit.ManBizApprovalService().SubmitBizApproval(ctx, `biz-reject`, 1)
	if res.Code != 1 {
		t.Fatalf(`提交审批失败: %s`, res.Message)
	}
	approvalId, _ := res.Data.(map[string]any)[`approvalId`].(string)

	kitAsUser(t, `uA`)
	taskId := kitTaskIdOf(t, ctx, approvalId, `uA`)
	if res := morekit.ManBizApprovalService().ApproveBizApprovalTask(ctx, taskId, false, `资料不全`); res.Code != 1 {
		t.Fatalf(`驳回失败: %s`, res.Message)
	}
	approval, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalDto{Id: approvalId})
	if err != nil {
		t.Fatalf(`回查审批实例失败: %v`, err)
	}
	if approval.ApprovalStatus != 3 || approval.BizStatus != 3 {
		t.Fatalf(`驳回后实例应为已拒绝，实际 status=%d biz=%d`, approval.ApprovalStatus, approval.BizStatus)
	}
	total, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetCount(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approvalId, TaskStatus: 1})
	if err != nil {
		t.Fatalf(`统计待办失败: %v`, err)
	}
	if total != 0 {
		t.Fatalf(`驳回后不应残留待办，实际 %d`, total)
	}
	if res := morekit.ManBizApprovalService().ApproveBizApprovalTask(ctx, taskId, true, ``); res.Code == 1 {
		t.Fatal(`已终结的实例再审批应被拒绝`)
	}
}

/** TestApprovalFlowWithdrawPermission 越权撤回被拒，本人撤回后实例置撤销且待办全关 by:Leftyer dt:2024-08-06 */
func TestApprovalFlowWithdrawPermission(t *testing.T) {
	kitWithApproval(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedTwoStepFlow(t, ctx, `撤回权限链`, `uA`, `uB`)
	kitAsUser(t, `uS`)
	res := morekit.ManBizApprovalService().SubmitBizApproval(ctx, `biz-withdraw`, 1)
	if res.Code != 1 {
		t.Fatalf(`提交审批失败: %s`, res.Message)
	}
	approvalId, _ := res.Data.(map[string]any)[`approvalId`].(string)

	kitAsUser(t, `uX`)
	if res := morekit.ManBizApprovalService().WithdrawBizApproval(ctx, `biz-withdraw`, `越权`); res.Code == 1 {
		t.Fatal(`非提交人撤回应被拒绝`)
	}
	kitAsUser(t, `uS`)
	if res := morekit.ManBizApprovalService().WithdrawBizApproval(ctx, `biz-withdraw`, `不办了`); res.Code != 1 {
		t.Fatalf(`本人撤回应成功: %s`, res.Message)
	}
	approval, err := kitrepository.BizApprovalRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.BizApprovalDto{Id: approvalId})
	if err != nil {
		t.Fatalf(`回查审批实例失败: %v`, err)
	}
	if approval.ApprovalStatus != 4 {
		t.Fatalf(`撤回后实例应为已撤销，实际 %d`, approval.ApprovalStatus)
	}
	todo, err := kitrepository.BizApprovalTaskRepo(kitrepository.DBManager).GetCount(ctx, kitrepository.BizApprovalTaskDto{ApprovalId: approvalId, TaskStatus: 1})
	if err != nil {
		t.Fatalf(`统计待办失败: %v`, err)
	}
	if todo != 0 {
		t.Fatalf(`撤回后待办应全部关闭，实际 %d`, todo)
	}
}

/** TestApprovalFlowBlockedWhenSwitchOff 开关关闭时提交与待办查询都直接挡回，不落到建表异常 by:Leftyer dt:2024-08-06 */
func TestApprovalFlowBlockedWhenSwitchOff(t *testing.T) {
	withBizServiceDB(t)
	prev := morekit.ApprovalEnabled()
	morekit.SetFeatureFlags(morekit.EnableShare, false)
	t.Cleanup(func() { morekit.SetFeatureFlags(morekit.EnableShare, prev) })
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManBizApprovalService()
	if res := svc.SubmitBizApproval(ctx, `biz-off`, 1); res.Code == 1 || !strings.Contains(res.Message, `未启用`) {
		t.Fatalf(`开关关闭提交应被挡回，实际 %v %s`, res.Code, res.Message)
	}
	if res := svc.GetMyApprovalTaskPage(ctx, kitrepository.BizApprovalTaskQuery{}); res.Code == 1 || !strings.Contains(res.Message, `未启用`) {
		t.Fatalf(`开关关闭查待办应被挡回，实际 %v %s`, res.Code, res.Message)
	}
}

/** TestSaveFlowRejectsMixedNodeWithoutBothSides 整链保存时混合节点缺一侧也要在事务内被拒 by:Leftyer dt:2024-08-06 */
func TestSaveFlowRejectsMixedNodeWithoutBothSides(t *testing.T) {
	withBizServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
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
