/** morekit_Service_RolePermis_test.go 权限矩阵编辑合并、按角色清空与默认授权回填的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestEditSysRolePermisKeepsUnsetFields 权限矩阵只回传一格时，roleid/menuid 必须保留 by:Leftyer dt:2024-08-06 */
func TestEditSysRolePermisKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	rp := &kitrepository.SysRolePermis{RoleId: `role1`, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1, DataScope: 2, Extensions: `{"a":1}`}
	if err := repo.Add(ctx, rp); err != nil {
		t.Fatalf(`写入授权失败: %v`, err)
	}
	if res := morekit.ManSysRolePermisService().EditSysRolePermis(ctx, kitrepository.SysRolePermisDto{Id: rp.Id, DataScope: 3}); res.Code != 1 {
		t.Fatalf(`编辑授权失败: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysRolePermisDto{Id: rp.Id})
	if err != nil {
		t.Fatalf(`回读授权失败: %v`, err)
	}
	if got.DataScope != 3 {
		t.Fatalf(`datascope 应被覆盖，实际 %d`, got.DataScope)
	}
	if got.RoleId != `role1` || got.MenuId != `menu1` || got.ActionId != `act1` || got.Extensions != `{"a":1}` {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestClearByRoleRemovesAll 按角色清空必须一次清干净，且不碰其他角色 by:Leftyer dt:2024-08-06 */
func TestClearByRoleRemovesAll(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	r1, r2 := seedRole(t, ctx, `role1`, `角色1`), seedRole(t, ctx, `role2`, `角色2`)
	for i, roleId := range []string{r1, r1, r1, r2} {
		if err := repo.Add(ctx, &kitrepository.SysRolePermis{RoleId: roleId, MenuId: `menu` + string(rune('a'+i)), ResourceType: 1}); err != nil {
			t.Fatalf(`写入授权失败: %v`, err)
		}
	}
	if res := morekit.ManSysRolePermisService().ClearByRole(ctx, r1); res.Code != 1 {
		t.Fatalf(`清空失败: %s`, res.Message)
	}
	left, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: r1})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(left) != 0 {
		t.Fatalf(`role1 应清空，剩余 %d 条`, len(left))
	}
	other, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: r2})
	if err != nil || len(other) != 1 {
		t.Fatalf(`role2 不得受影响: len=%d err=%v`, len(other), err)
	}
}

/** TestEnsureRoleMenuGrantsIdempotent 默认授权回填：首轮补菜单、第二轮为零，且行数与菜单数一致 by:Leftyer dt:2024-08-06 */
func TestEnsureRoleMenuGrantsIdempotent(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	if err := kitrepository.SysActionRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysAction{ActCode: `VIEW`, ActName: `查看`, BitFlag: 1}); err != nil {
		t.Fatalf(`写入动作失败: %v`, err)
	}
	for i, cateType := range []int{1, 3} {
		if err := kitrepository.SysCategoryRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysCategory{Title: `菜单` + string(rune('A'+i)), CategoryType: cateType, CategoryStatus: 1}); err != nil {
			t.Fatalf(`写入分类失败: %v`, err)
		}
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysRole{RoleCode: `role1`, RoleName: `角色1`}); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	first, err := morekit.EnsureRoleMenuGrants(ctx)
	if err != nil {
		t.Fatalf(`首轮回填失败: %v`, err)
	}
	if first != 2 {
		t.Fatalf(`两个菜单应对应 2 条授权，实际 %d`, first)
	}
	second, err := morekit.EnsureRoleMenuGrants(ctx)
	if err != nil {
		t.Fatalf(`二轮回填失败: %v`, err)
	}
	if second != 0 {
		t.Fatalf(`回填必须幂等，第二轮实际补了 %d 条`, second)
	}
}
