/* morekit_Service_UserOrgRole_test.go 用户组织角色绑定的合并编辑、批量去重与整批重绑用例 by:Leftyer dt:2026-12-03 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* kitBindRows 取某用户当前全部绑定，返回 "org|role" 集合 by:Leftyer dt:2026-12-03 */
func kitBindRows(t *testing.T, userId string) map[string]bool {
	t.Helper()
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(
		context.Background(), kitrepository.SysUserOrgRoleDto{UserId: userId},
	)
	if err != nil {
		t.Fatalf("查询绑定失败: %v", err)
	}
	rows := make(map[string]bool, len(list))
	for _, uor := range list {
		rows[uor.OrgId+"|"+uor.RoleId] = true
	}
	return rows
}

/* TestEditSysUserOrgRoleKeepsUnsetFields 只改 orgId 时 userId/roleId 必须保留 by:Leftyer dt:2026-12-03 */
func TestEditSysUserOrgRoleKeepsUnsetFields(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	uor := &kitrepository.SysUserOrgRole{UserId: "u1", OrgId: "o1", RoleId: "r1"}
	if err := repo.Add(ctx, uor); err != nil {
		t.Fatalf("写入绑定失败: %v", err)
	}
	dto := kitrepository.SysUserOrgRoleDto{SysUserOrgRole: kitrepository.SysUserOrgRole{OrgId: "o2"}}
	dto.Id = uor.Id
	if res := morekit.ManSysUserOrgRoleService().EditSysUserOrgRole(ctx, dto); res.Code != 1 {
		t.Fatalf("编辑失败: %s", res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysUserOrgRoleDto{Id: uor.Id})
	if err != nil {
		t.Fatalf("回读失败: %v", err)
	}
	if got.OrgId != "o2" || got.UserId != "u1" || got.RoleId != "r1" {
		t.Fatalf("未提交字段被清空: %+v", got)
	}
}

/* TestBindUserOrgRolesReplacesAndDedupes 重绑按笛卡尔积替换旧行，重复入参不得插重 by:Leftyer dt:2026-12-03 */
func TestBindUserOrgRolesReplacesAndDedupes(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	if res := svc.BindUserOrgRoles(ctx, "u1", []string{"o1", "o2"}, []string{"r1"}); res.Code != 1 {
		t.Fatalf("首轮绑定失败: %s", res.Message)
	}
	if rows := kitBindRows(t, "u1"); len(rows) != 2 {
		t.Fatalf("应绑 2 条，实际 %d", len(rows))
	}
	if res := svc.BindUserOrgRoles(ctx, "u1", []string{"o1", "o1"}, []string{"r1", "r2"}); res.Code != 1 {
		t.Fatalf("二轮绑定失败: %s", res.Message)
	}
	rows := kitBindRows(t, "u1")
	if len(rows) != 2 || !rows["o1|r1"] || !rows["o1|r2"] {
		t.Fatalf("重绑结果错误: %v", rows)
	}
	if res := svc.BindUserOrgRoles(ctx, "u1", []string{"o1"}, []string{"r1", "r2"}); res.Code != 1 {
		t.Fatalf("三轮绑定失败: %s", res.Message)
	}
	if again := kitBindRows(t, "u1"); len(again) != 2 {
		t.Fatalf("无变更时不得插重，实际 %d 条", len(again))
	}
}

/* TestBatchAddSysUserOrgRoleSkipsDuplicates 批量新增批内去重，且与已有绑定比对不重复插 by:Leftyer dt:2026-12-03 */
func TestBatchAddSysUserOrgRoleSkipsDuplicates(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	dtos := []kitrepository.SysUserOrgRoleDto{
		{SysUserOrgRole: kitrepository.SysUserOrgRole{UserId: "u1", OrgId: "o1", RoleId: "r1"}},
		{SysUserOrgRole: kitrepository.SysUserOrgRole{UserId: "u1", OrgId: "o1", RoleId: "r1"}},
		{SysUserOrgRole: kitrepository.SysUserOrgRole{UserId: "u1", OrgId: "o2", RoleId: "r1"}},
	}
	if res := svc.BatchAddSysUserOrgRole(ctx, dtos); res.Code != 1 {
		t.Fatalf("批量新增失败: %s", res.Message)
	}
	if rows := kitBindRows(t, "u1"); len(rows) != 2 {
		t.Fatalf("批内去重后应 2 条，实际 %d", len(rows))
	}
	if res := svc.BatchAddSysUserOrgRole(ctx, dtos); res.Code != 1 {
		t.Fatalf("二次批量新增失败: %s", res.Message)
	}
	if rows := kitBindRows(t, "u1"); len(rows) != 2 {
		t.Fatalf("已有绑定不得重复插，实际 %d 条", len(rows))
	}
}

/* TestClearByUserRemovesAll 一次清空该用户全部绑定，不碰他人 by:Leftyer dt:2026-12-03 */
func TestClearByUserRemovesAll(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, u := range []string{"u1", "u1", "u2"} {
		if err := repo.Add(ctx, &kitrepository.SysUserOrgRole{UserId: u, OrgId: "o1", RoleId: u + "r"}); err != nil {
			t.Fatalf("写入绑定失败: %v", err)
		}
	}
	if res := svc.ClearByUser(ctx, "u1"); res.Code != 1 {
		t.Fatalf("清空失败: %s", res.Message)
	}
	if rows := kitBindRows(t, "u1"); len(rows) != 0 {
		t.Fatalf("u1 应清空，剩余 %d", len(rows))
	}
	if rows := kitBindRows(t, "u2"); len(rows) != 1 {
		t.Fatalf("u2 不得受影响，实际 %d", len(rows))
	}
}
