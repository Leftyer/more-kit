/** morekit_Service_Org_test.go 组织父链校验、删组织清绑定与批量删子节点检查的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitSeedOrg 写入一个组织节点并返回实体 by:Leftyer dt:2024-08-06 */
func kitSeedOrg(t *testing.T, code, parentId string) *kitrepository.SysOrg {
	t.Helper()
	org := &kitrepository.SysOrg{OrgCode: code, OrgName: code + `名`, ParentId: parentId, SortOrder: 1}
	if err := kitrepository.SysOrgRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), org); err != nil {
		t.Fatalf(`写入组织失败: %v`, err)
	}
	return org
}

/** TestEditSysOrgRejectsDanglingParent 父级不存在时必须报错 by:Leftyer dt:2024-08-06 */
func TestEditSysOrgRejectsDanglingParent(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	org := kitSeedOrg(t, `ORG-A`, ``)
	dto := kitrepository.SysOrgDto{OrgCode: `ORG-A`, OrgName: `ORG-A名`, SortOrder: 1}
	dto.Id, dto.ParentId = org.Id, `missing-parent`
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 0 || res.Message != `父级组织不存在` {
		t.Fatalf(`应拦下不存在的父级，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysOrgRejectsCycle 父级选到自己的子孙必须拒绝 by:Leftyer dt:2024-08-06 */
func TestEditSysOrgRejectsCycle(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := kitSeedOrg(t, `ROOT`, ``)
	child := kitSeedOrg(t, `CHILD`, root.Id)
	dto := kitrepository.SysOrgDto{OrgCode: `ROOT`, OrgName: `ROOT名`, SortOrder: 1}
	dto.Id, dto.ParentId = root.Id, child.Id
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 0 || res.Message != `不能将父级设置为自己的子组织，避免循环引用` {
		t.Fatalf(`成环应被拒绝，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestRemoveSysOrgClearsUserBinds 删组织后用户绑定必须一起清掉，不能留着指向已删组织 by:Leftyer dt:2024-08-06 */
func TestRemoveSysOrgClearsUserBinds(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	org := kitSeedOrg(t, `ORG-X`, ``)
	keep := kitSeedOrg(t, `ORG-Y`, ``)
	binds := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, orgId := range []string{org.Id, keep.Id} {
		if err := binds.Add(ctx, &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: orgId, RoleId: `r1`}); err != nil {
			t.Fatalf(`写入绑定失败: %v`, err)
		}
	}
	if res := morekit.ManSysOrgService().RemoveSysOrg(ctx, org.Id); res.Code != 1 {
		t.Fatalf(`删除组织失败: %s`, res.Message)
	}
	left, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgId: org.Id})
	if err != nil {
		t.Fatalf(`查询绑定失败: %v`, err)
	}
	if len(left) != 0 {
		t.Fatalf(`已删组织的绑定应清空，剩余 %d`, len(left))
	}
	if rest, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgId: keep.Id}); err != nil || len(rest) != 1 {
		t.Fatalf(`其他组织绑定不得受影响: len=%d err=%v`, len(rest), err)
	}
}

/** TestBatchRemoveSysOrgChecksChildrenOnce 批量删除一次查子节点，命中任一子节点整批拒绝 by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysOrgChecksChildrenOnce(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := kitSeedOrg(t, `B-ROOT`, ``)
	kitSeedOrg(t, `B-CHILD`, root.Id)
	lonely := kitSeedOrg(t, `B-LONELY`, ``)
	res := morekit.ManSysOrgService().BatchRemoveSysOrg(ctx, []string{lonely.Id, root.Id})
	if res.Code != 0 {
		t.Fatalf(`有子组织时整批应拒绝，实际 code=%v`, res.Code)
	}
	if again, _ := kitrepository.SysOrgRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysOrgDto{Id: lonely.Id}); again == nil {
		t.Fatal(`整批拒绝时不得删除任何一行`)
	}
	if res := morekit.ManSysOrgService().BatchRemoveSysOrg(ctx, []string{lonely.Id}); res.Code != 1 {
		t.Fatalf(`无子节点应删成功: %s`, res.Message)
	}
}
