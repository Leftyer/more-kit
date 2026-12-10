/** morekit_Service_User_test.go 账号编辑合并、批量删除不改入参、删用户清绑定与账号唯一的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitSeedUser 写入一个账号并返回实体 by:Leftyer dt:2024-08-06 */
func kitSeedUser(t *testing.T, accountNo string) *kitrepository.SysUser {
	t.Helper()
	user := &kitrepository.SysUser{AccountNo: accountNo, Phone: `13800000000`, AccountPwd: `x`, IsActive: 1, AccountType: 2}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), user); err != nil {
		t.Fatalf(`写入用户失败: %v`, err)
	}
	return user
}

/** TestEditSysUserKeepsUnsetFields 只改账号名时手机号/工号/头像/备注/账号类型必须保留 by:Leftyer dt:2024-08-06 */
func TestEditSysUserKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `leftyer`)
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	seeded, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	seeded.WkNo, seeded.Avatar, seeded.Remark = `WK-1`, `/Avatar/a.png`, `备注`
	if err := repo.Edit(ctx, seeded); err != nil {
		t.Fatalf(`补齐字段失败: %v`, err)
	}

	dto := kitrepository.SysUserDto{AccountNo: `leftyer2`, IsActive: 1, Id: user.Id}
	if res := morekit.ManSysUserService().EditSysUser(ctx, dto); res.Code != 1 {
		t.Fatalf(`编辑失败: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if got.AccountNo != `leftyer2` || got.Phone != `13800000000` || got.WkNo != `WK-1` || got.Avatar != `/Avatar/a.png` || got.Remark != `备注` || got.AccountType != 2 {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestBatchRemoveSysUserKeepsArgIntact 批量删除会剔除保留账号，但不得就地改写调用方切片 by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysUserKeepsArgIntact(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := kitSeedUser(t, `root-acc`)
	rootRepo := kitrepository.SysUserRepo(kitrepository.DBManager)
	rootEntity, err := rootRepo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	rootEntity.AccountType = 1
	if err := rootRepo.Edit(ctx, rootEntity); err != nil {
		t.Fatalf(`改账号类型失败: %v`, err)
	}
	normal := kitSeedUser(t, `normal-acc`)

	ids := []string{root.Id, normal.Id}
	if res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, ids); res.Code != 1 {
		t.Fatalf(`批量删除失败: %s`, res.Message)
	}
	if ids[0] != root.Id || ids[1] != normal.Id {
		t.Fatalf(`入参切片被就地改写: %v`, ids)
	}
	if _, err := rootRepo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id}); err != nil {
		t.Fatalf(`保留账号不得被删: %v`, err)
	}
}

/** TestRemoveSysUserClearsBinds 删用户后其组织角色绑定必须一起清掉 by:Leftyer dt:2024-08-06 */
func TestRemoveSysUserClearsBinds(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `bind-user`)
	other := kitSeedUser(t, `bind-other`)
	binds := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, userId := range []string{user.Id, other.Id} {
		if err := binds.Add(ctx, &kitrepository.SysUserOrgRole{UserId: userId, OrgId: `o1`, RoleId: `r1`}); err != nil {
			t.Fatalf(`写入绑定失败: %v`, err)
		}
	}
	if res := morekit.ManSysUserService().RemoveSysUser(ctx, user.Id); res.Code != 1 {
		t.Fatalf(`删除用户失败: %s`, res.Message)
	}
	if left, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: user.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`已删用户的绑定应清空: len=%d err=%v`, len(left), err)
	}
	if rest, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{UserId: other.Id}); err != nil || len(rest) != 1 {
		t.Fatalf(`其他用户绑定不得受影响: len=%d err=%v`, len(rest), err)
	}
}

/** TestAddSysUserRejectsDuplicateAccount 同一账号不得重复新增 by:Leftyer dt:2024-08-06 */
func TestAddSysUserRejectsDuplicateAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	kitSeedUser(t, `dup-acc`)
	dto := kitrepository.SysUserDto{AccountNo: `dup-acc`, Phone: `13900000000`, AccountPwd: `pwd123`, IsActive: 1}
	if res := morekit.ManSysUserService().AddSysUser(ctx, dto); res.Code != 0 {
		t.Fatalf(`重复账号应被拒绝，实际 code=%v`, res.Code)
	}
}
