/** service_approval_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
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

/** TestAddSysOrgRejectsBlank 全空格的组织编码/名称必须被拒，不能落成空白行 by:Leftyer dt:2024-08-06 */
func TestAddSysOrgRejectsBlank(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	res := morekit.ManSysOrgService().AddSysOrg(ctx, kitrepository.SysOrgDto{OrgCode: `   `, OrgName: `  `, SortOrder: 1})
	if res.Code != 0 || res.Message != `组织编码不能为空` {
		t.Fatalf(`空白编码应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	res = morekit.ManSysOrgService().AddSysOrg(ctx, kitrepository.SysOrgDto{OrgCode: `ORG-BLANK`, OrgName: `  `, SortOrder: 1})
	if res.Code != 0 || res.Message != `组织名称不能为空` {
		t.Fatalf(`空白名称应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysOrgKeepsTrimmed 编辑时首尾空白被去掉后落库 by:Leftyer dt:2024-08-06 */
func TestEditSysOrgKeepsTrimmed(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	org := kitSeedOrg(t, `ORG-T`, ``)
	dto := kitrepository.SysOrgDto{OrgCode: ` ORG-T `, OrgName: ` 新名 `, SortOrder: 1, Id: org.Id}
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 1 {
		t.Fatalf(`编辑应成功，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	saved, err := kitrepository.SysOrgRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysOrgDto{Id: org.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if saved.OrgCode != `ORG-T` || saved.OrgName != `新名` {
		t.Fatalf(`首尾空白未去掉: %q %q`, saved.OrgCode, saved.OrgName)
	}
}

/** TestAddSysCategoryRejectsBlank 空白分类名/图标/标识都要拦下 by:Leftyer dt:2024-08-06 */
func TestAddSysCategoryRejectsBlank(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cases := []struct {
		dto kitrepository.SysCategoryDto
		msg string
	}{
		{kitrepository.SysCategoryDto{Title: ` `, Icon: `i`, Tag: `t`}, `分类名称不能为空`},
		{kitrepository.SysCategoryDto{Title: `t`, Icon: ` `, Tag: `t`}, `分类图标不能为空`},
		{kitrepository.SysCategoryDto{Title: `t`, Icon: `i`, Tag: ` `}, `分类标识Tag不能为空`},
	}
	for _, c := range cases {
		if res := morekit.ManSysCategoryService().AddSysCategory(ctx, c.dto); res.Code != 0 || res.Message != c.msg {
			t.Fatalf(`期望 %s，实际 code=%v msg=%s`, c.msg, res.Code, res.Message)
		}
	}
}

/** TestGetDescendantOrgIdsEmptyRoot 空根 id 不得返回空串元素，也不得把整棵树当后代 by:Leftyer dt:2024-08-06 */
func TestGetDescendantOrgIdsEmptyRoot(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	kitSeedOrg(t, `ROOT-1`, ``)
	ids, err := morekit.GetDescendantOrgIds(ctx, `  `)
	if err != nil {
		t.Fatalf(`空根不应报错: %v`, err)
	}
	if len(ids) != 0 {
		t.Fatalf(`空根应返回空列表，实际 %v`, ids)
	}
}

/** TestEditSysRoleKeepsRootCode 保留角色不允许改 rolecode，否则改完就能删掉管理员角色 by:Leftyer dt:2024-08-06 */
func TestEditSysRoleKeepsRootCode(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	role := &kitrepository.SysRole{RoleCode: `super_admin`, RoleName: `超级管理员`, SortOrder: 1}
	if err := repo.Add(ctx, role); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	dto := kitrepository.SysRoleDto{RoleCode: `normal`, RoleName: `改个名`, SortOrder: 1, Id: role.Id}
	if res := morekit.ManSysRoleService().EditSysRole(ctx, dto); res.Code != 0 || res.Message != `系统保留角色的角色编码不允许修改` {
		t.Fatalf(`保留角色改编码应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	dto.RoleCode = `super_admin`
	if res := morekit.ManSysRoleService().EditSysRole(ctx, dto); res.Code != 1 {
		t.Fatalf(`仅改名应成功，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** withServiceDB 把服务层全局 DBManager 与登录快照一并对齐临时库，用例结束恢复原值 by:Leftyer dt:2024-08-06 */
func withServiceDB(t *testing.T) {
	t.Helper()
	prevDB, prevUser := kitrepository.DBManager, kitrepository.GetCurrentUserInfo()
	morekit.SetDBManager(newKitRepoSysDB(t))
	kitrepository.SetCurrentUserInfo(nil)
	t.Cleanup(func() {
		morekit.SetDBManager(prevDB)
		kitrepository.SetCurrentUserInfo(prevUser)
	})
}

/** TestEditSysLogKeepsUnsetFields 补录只带标题时，原描述/操作人/级别/分类必须原样保留 by:Leftyer dt:2024-08-06 */
func TestEditSysLogKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysLogRepo(kitrepository.DBManager)
	log := &kitrepository.SysLog{LogTitle: `原始标题`, LogDescription: `原始描述`, Operator: `u001`, LogLevel: 2, LogType: 3}
	if err := repo.Add(ctx, log); err != nil {
		t.Fatalf(`写入日志失败: %v`, err)
	}
	if res := morekit.ManSysLogService().EditSysLog(ctx, kitrepository.SysLogDto{Id: log.Id, LogTitle: `补录标题`}); res.Code != 1 {
		t.Fatalf(`补录应成功，实际: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysLogDto{Id: log.Id})
	if err != nil {
		t.Fatalf(`回读日志失败: %v`, err)
	}
	if got.LogTitle != `补录标题` {
		t.Fatalf(`标题应被覆盖，实际 %q`, got.LogTitle)
	}
	if got.LogDescription != `原始描述` || got.Operator != `u001` || got.LogLevel != 2 || got.LogType != 3 {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestRemoveSysUserProtectsRootByAccountType 根账号保护按表内 accounttype 判定 数据库重建后 UUID 变化，白名单不再命中，删除必须仍被拒绝 by:Leftyer dt:2024-08-06 */
func TestRemoveSysUserProtectsRootByAccountType(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	root := &kitrepository.SysUser{AccountNo: `root_dynamic`, IsActive: 1, AccountType: 1}
	normal := &kitrepository.SysUser{AccountNo: `normal_user`, IsActive: 1, AccountType: 2}
	for _, u := range []*kitrepository.SysUser{root, normal} {
		if err := repo.Add(ctx, u); err != nil {
			t.Fatalf(`写入用户失败: %v`, err)
		}
	}
	if kitrepository.IgnoreRootsUser(root.Id) {
		t.Fatalf(`用例前提失效：动态生成的根账号不应命中 UUID 白名单`)
	}
	if res := morekit.ManSysUserService().RemoveSysUser(ctx, root.Id); res.Code == 1 {
		t.Fatalf(`根账号必须拒绝删除`)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id}); err != nil {
		t.Fatalf(`根账号被误删: %v`, err)
	}
	if res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{root.Id}); res.Code == 1 {
		t.Fatalf(`只含根账号的批量删除必须拒绝`)
	}
	if res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{root.Id, normal.Id}); res.Code != 1 {
		t.Fatalf(`混入普通账号的批量删除应成功，实际: %s`, res.Message)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: normal.Id}); !errors.Is(err, kitrepository.ErrRecordNotFound) {
		t.Fatalf(`普通账号应已软删除，实际: %v`, err)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id}); err != nil {
		t.Fatalf(`批量删除不得波及根账号: %v`, err)
	}
}
