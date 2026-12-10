/** morekit_Service_RoleAction_test.go 角色保留守卫、删角色清授权绑定与删操作清授权位的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestRemoveSysRoleProtectsByRoleCode 保留角色按 rolecode 判定，换机器后 UUID 变了也要拦住 by:Leftyer dt:2024-08-06 */
func TestRemoveSysRoleProtectsByRoleCode(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	admin := &kitrepository.SysRole{RoleCode: `admin`, RoleName: `管理员`, SortOrder: 1}
	normal := &kitrepository.SysRole{RoleCode: `viewer`, RoleName: `只读`, SortOrder: 2}
	for _, r := range []*kitrepository.SysRole{admin, normal} {
		if err := repo.Add(ctx, r); err != nil {
			t.Fatalf(`写入角色失败: %v`, err)
		}
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, admin.Id); res.Code != 0 {
		t.Fatalf(`admin 角色应禁止删除，实际 code=%v`, res.Code)
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, normal.Id); res.Code != 1 {
		t.Fatalf(`普通角色应可删除: %s`, res.Message)
	}
}

/** TestBatchRemoveSysRoleKeepsArgIntact 批量删除剔除保留角色时不改写入参 by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysRoleKeepsArgIntact(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	root := &kitrepository.SysRole{RoleCode: `root`, RoleName: `超管`, SortOrder: 1}
	normal := &kitrepository.SysRole{RoleCode: `editor`, RoleName: `编辑`, SortOrder: 2}
	for _, r := range []*kitrepository.SysRole{root, normal} {
		if err := repo.Add(ctx, r); err != nil {
			t.Fatalf(`写入角色失败: %v`, err)
		}
	}
	ids := []string{root.Id, normal.Id}
	if res := morekit.ManSysRoleService().BatchRemoveSysRole(ctx, ids); res.Code != 1 {
		t.Fatalf(`批量删除失败: %s`, res.Message)
	}
	if ids[0] != root.Id || ids[1] != normal.Id {
		t.Fatalf(`入参切片被就地改写: %v`, ids)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: root.Id}); err != nil {
		t.Fatalf(`保留角色不得被删: %v`, err)
	}
}

/** TestRemoveSysRoleClearsAssets 删角色要一并清掉它的授权行与用户绑定 by:Leftyer dt:2024-08-06 */
func TestRemoveSysRoleClearsAssets(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	role := &kitrepository.SysRole{RoleCode: `temp`, RoleName: `临时`, SortOrder: 1}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, role); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	permis := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	if err := permis.Add(ctx, &kitrepository.SysRolePermis{RoleId: role.Id, MenuId: `m1`, ResourceType: 1}); err != nil {
		t.Fatalf(`写入授权失败: %v`, err)
	}
	binds := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	if err := binds.Add(ctx, &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: `o1`, RoleId: role.Id}); err != nil {
		t.Fatalf(`写入绑定失败: %v`, err)
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, role.Id); res.Code != 1 {
		t.Fatalf(`删除角色失败: %s`, res.Message)
	}
	if left, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: role.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`角色授权应清空: len=%d err=%v`, len(left), err)
	}
	if left, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{RoleId: role.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`角色绑定应清空: len=%d err=%v`, len(left), err)
	}
}

/** TestRemoveSysActionClearsPermis 删操作后授权位不能留着悬空 actionid by:Leftyer dt:2024-08-06 */
func TestRemoveSysActionClearsPermis(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	act := &kitrepository.SysAction{ActCode: `EDIT`, ActName: `编辑`, ResourceType: 1, BitFlag: 2}
	keep := &kitrepository.SysAction{ActCode: `VIEW`, ActName: `查看`, ResourceType: 1, BitFlag: 1}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)
	for _, a := range []*kitrepository.SysAction{act, keep} {
		if err := repo.Add(ctx, a); err != nil {
			t.Fatalf(`写入操作失败: %v`, err)
		}
	}
	permis := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, actionId := range []string{act.Id, keep.Id} {
		if err := permis.Add(ctx, &kitrepository.SysRolePermis{RoleId: `r1`, MenuId: `m1`, ActionId: actionId, ResourceType: 1}); err != nil {
			t.Fatalf(`写入授权失败: %v`, err)
		}
	}
	if res := morekit.ManSysActionService().RemoveSysAction(ctx, act.Id); res.Code != 1 {
		t.Fatalf(`删除操作失败: %s`, res.Message)
	}
	if left, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{ActionId: act.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`被删操作的授权应清空: len=%d err=%v`, len(left), err)
	}
	if rest, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{ActionId: keep.Id}); err != nil || len(rest) != 1 {
		t.Fatalf(`其他操作的授权不得受影响: len=%d err=%v`, len(rest), err)
	}
}

/** TestAddSysRoleSortOrderAppends 新角色排序号顺延到末尾 by:Leftyer dt:2024-08-06 */
func TestAddSysRoleSortOrderAppends(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	seeded := &kitrepository.SysRole{RoleCode: `first`, RoleName: `第一`, SortOrder: 7}
	if err := repo.Add(ctx, seeded); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	res := morekit.ManSysRoleService().AddSysRole(ctx, kitrepository.SysRoleDto{RoleCode: `second`, RoleName: `第二`})
	if res.Code != 1 {
		t.Fatalf(`新增角色失败: %s`, res.Message)
	}
	list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: `second`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`回读失败: len=%d err=%v`, len(list), err)
	}
	if list[0].SortOrder != 8 {
		t.Fatalf(`排序号应顺延为 8，实际 %d`, list[0].SortOrder)
	}
}
