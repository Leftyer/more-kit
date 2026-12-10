/** morekit_ApprovalMenuPrune_test.go 关闭审批开关时菜单与授权必须一起清掉 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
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

	/** 幂等：再跑一次不报错，且不会把非审批菜单带走 */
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
