/* morekit_KitRepository_Biz_test.go Test-define by:Leftyer dt:2026-10-14 */

package unitTest

import (
	"context"
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 审批仓储用例使用的固定业务单号 */
const bizFixtureID = "biz1"

/* kitRepoBizSchema 5 张审批仓储表 DDL（列与模型 db 标签保持一致） */
const kitRepoBizSchema = `CREATE TABLE IF NOT EXISTS biz_approval (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  biz_id TEXT, org_id TEXT, role_id TEXT, flow_id TEXT, current_node_id TEXT,
  approval_type INTEGER, approval_status INTEGER, biz_status INTEGER, biz_result_status INTEGER, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_flow (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  flow_name TEXT, org_id TEXT, biz_type INTEGER, flow_type INTEGER, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_flow_node (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  flow_id TEXT, node_name TEXT, node_id TEXT, node_type INTEGER, sort_order INTEGER,
  approver_type INTEGER, org_ids TEXT, user_ids TEXT, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_record (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  biz_id TEXT, org_id TEXT, role_id TEXT, node_id TEXT, approver TEXT, approval_status INTEGER,
  approval_action INTEGER, approval_comment TEXT, delegate_to_id TEXT, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_task (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  approval_id TEXT, biz_id TEXT, org_id TEXT, role_id TEXT, node_id TEXT, approver TEXT,
  approval_status INTEGER, task_status INTEGER, task_done_time TEXT, operator TEXT
);
`

/* newKitRepoBizDB 创建临时 SQLite 并建 5 张审批仓储表 */
func newKitRepoBizDB(t *testing.T) morekit.DBer {
	t.Helper()
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "kitrepo_biz", ConnStr: t.TempDir()}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf("DBCore init fail: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := execKitRepoSchema(db, kitRepoBizSchema); err != nil {
		t.Fatalf("%v", err)
	}
	return db
}

/* TestKitRepositoryBizApproval by:Leftyer dt:2026-10-14 */
func TestKitRepositoryBizApproval(t *testing.T) {
	fmt.Println(`========== TestKitRepositoryBizApproval Begin ==========`)
	db := newKitRepoBizDB(t)
	repo := kitrepository.BizApprovalRepo(db)
	ctx := context.Background()

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.BizApproval {
		seq++
		return &kitrepository.BizApproval{
			BizId: fmt.Sprintf("biz%d", seq), OrgId: "o1", RoleId: "r1", FlowId: "f1", CurrentNodeId: "n1",
			ApprovalType: 1, ApprovalStatus: 1, BizStatus: 1, BizResultStatus: 1, Operator: repoOperator,
		}
	})

	dto := kitrepository.BizApprovalDto{
		BizId: bizFixtureID}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.BizApprovalDto{
		BizIdIn: []string{bizFixtureID, "biz2"}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoOrg := kitrepository.BizApprovalDto{
		OrgId: "o1"}
	kitRepoCount(t, repo, dtoOrg, 2)

	dtoType := kitrepository.BizApprovalDto{
		ApprovalType: 1}
	kitRepoCount(t, repo, dtoType, 2)

	dtoStatus := kitrepository.BizApprovalDto{
		ApprovalStatus: 1}
	kitRepoCount(t, repo, dtoStatus, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.BizApprovalDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.BizApprovalDto{}, 0)
	fmt.Println(`========== TestKitRepositoryBizApproval End ==========`)
}

/* TestKitRepositoryBizApprovalFlow by:Leftyer dt:2026-10-14 */
func TestKitRepositoryBizApprovalFlow(t *testing.T) {
	fmt.Println(`========== TestKitRepositoryBizApprovalFlow Begin ==========`)
	db := newKitRepoBizDB(t)
	repo := kitrepository.BizApprovalFlowRepo(db)
	ctx := context.Background()

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.BizApprovalFlow {
		seq++
		return &kitrepository.BizApprovalFlow{
			FlowName: fmt.Sprintf("流程%d", seq), OrgId: "o1", BizType: 1, FlowType: 1, Operator: repoOperator,
		}
	})

	dtoLike := kitrepository.BizApprovalFlowDto{
		FlowNameLike: "流程"}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoOrg := kitrepository.BizApprovalFlowDto{
		OrgId: "o1"}
	kitRepoCount(t, repo, dtoOrg, 2)

	dtoBizType := kitrepository.BizApprovalFlowDto{
		BizType: 1}
	kitRepoCount(t, repo, dtoBizType, 2)

	dtoFlowType := kitrepository.BizApprovalFlowDto{
		FlowType: 1}
	kitRepoCount(t, repo, dtoFlowType, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.BizApprovalFlowDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.BizApprovalFlowDto{}, 0)
	fmt.Println(`========== TestKitRepositoryBizApprovalFlow End ==========`)
}

/* TestKitRepositoryBizApprovalFlowNode by:Leftyer dt:2026-10-14 */
func TestKitRepositoryBizApprovalFlowNode(t *testing.T) {
	fmt.Println(`========== TestKitRepositoryBizApprovalFlowNode Begin ==========`)
	db := newKitRepoBizDB(t)
	repo := kitrepository.BizApprovalFlowNodeRepo(db)
	ctx := context.Background()

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.BizApprovalFlowNode {
		seq++
		return &kitrepository.BizApprovalFlowNode{
			FlowId: "f1", NodeName: fmt.Sprintf("节点%d", seq), NodeId: fmt.Sprintf("n%d", seq), NodeType: 1,
			SortOrder: seq, ApproverType: 1, Operator: repoOperator,
		}
	})

	dtoFlow := kitrepository.BizApprovalFlowNodeDto{
		FlowId: "f1"}
	kitRepoCount(t, repo, dtoFlow, 2)

	dtoNode := kitrepository.BizApprovalFlowNodeDto{
		NodeId: "n1"}
	kitRepoCount(t, repo, dtoNode, 1)

	dtoIn := kitrepository.BizApprovalFlowNodeDto{
		NodeIdIn: []string{"n1", "n2"}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoLike := kitrepository.BizApprovalFlowNodeDto{
		NodeNameLike: "节点"}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoType := kitrepository.BizApprovalFlowNodeDto{
		NodeType: 1}
	kitRepoCount(t, repo, dtoType, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.BizApprovalFlowNodeDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.BizApprovalFlowNodeDto{}, 0)
	fmt.Println(`========== TestKitRepositoryBizApprovalFlowNode End ==========`)
}

/* TestKitRepositoryBizApprovalRecord by:Leftyer dt:2026-10-14 */
func TestKitRepositoryBizApprovalRecord(t *testing.T) {
	fmt.Println(`========== TestKitRepositoryBizApprovalRecord Begin ==========`)
	db := newKitRepoBizDB(t)
	repo := kitrepository.BizApprovalRecordRepo(db)
	ctx := context.Background()

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.BizApprovalRecord {
		seq++
		return &kitrepository.BizApprovalRecord{
			BizId: bizFixtureID, OrgId: "o1", RoleId: "r1", NodeId: "n1", Approvaler: fmt.Sprintf("u%03d", seq),
			ApprovalStatus: 1, ApprovalAction: 1, ApprovalComment: "同意", Operator: repoOperator,
		}
	})

	dto := kitrepository.BizApprovalRecordDto{
		BizId: bizFixtureID}
	kitRepoCount(t, repo, dto, 2)

	dtoApprover := kitrepository.BizApprovalRecordDto{
		Approvaler: repoOperator}
	kitRepoCount(t, repo, dtoApprover, 1)

	dtoIn := kitrepository.BizApprovalRecordDto{
		ApprovalerIn: []string{repoOperator, "u002"}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoStatus := kitrepository.BizApprovalRecordDto{
		ApprovalStatus: 1}
	kitRepoCount(t, repo, dtoStatus, 2)

	dtoAction := kitrepository.BizApprovalRecordDto{
		ApprovalAction: 1}
	kitRepoCount(t, repo, dtoAction, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.BizApprovalRecordDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.BizApprovalRecordDto{}, 0)
	fmt.Println(`========== TestKitRepositoryBizApprovalRecord End ==========`)
}

/* TestKitRepositoryBizApprovalTask by:Leftyer dt:2026-10-14 */
func TestKitRepositoryBizApprovalTask(t *testing.T) {
	fmt.Println(`========== TestKitRepositoryBizApprovalTask Begin ==========`)
	db := newKitRepoBizDB(t)
	repo := kitrepository.BizApprovalTaskRepo(db)
	ctx := context.Background()

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.BizApprovalTask {
		seq++
		return &kitrepository.BizApprovalTask{
			ApprovalId: fmt.Sprintf("ap%d", seq), BizId: bizFixtureID, OrgId: "o1", RoleId: "r1", NodeId: "n1",
			Approvaler: fmt.Sprintf("u%03d", seq), ApprovalStatus: 1, TaskStatus: 1, Operator: repoOperator,
		}
	})

	dto := kitrepository.BizApprovalTaskDto{
		ApprovalId: "ap1"}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.BizApprovalTaskDto{
		ApprovalIdIn: []string{"ap1", "ap2"}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoBiz := kitrepository.BizApprovalTaskDto{
		BizId: bizFixtureID}
	kitRepoCount(t, repo, dtoBiz, 2)

	dtoApprover := kitrepository.BizApprovalTaskDto{
		Approvaler: repoOperator}
	kitRepoCount(t, repo, dtoApprover, 1)

	dtoTask := kitrepository.BizApprovalTaskDto{
		TaskStatus: 1}
	kitRepoCount(t, repo, dtoTask, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.BizApprovalTaskDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.BizApprovalTaskDto{}, 0)
	fmt.Println(`========== TestKitRepositoryBizApprovalTask End ==========`)
}
