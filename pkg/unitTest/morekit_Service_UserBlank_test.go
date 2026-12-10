/** morekit_Service_UserBlank_test.go 账号空白入参、保留账号类型守卫与批量删除不存在 id 的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestAddSysUserRejectsBlankAccount 全空格账号/手机号必须被拒 by:Leftyer dt:2024-08-06 */
func TestAddSysUserRejectsBlankAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysUserService()
	if res := svc.AddSysUser(ctx, kitrepository.SysUserDto{AccountNo: `   `, Phone: `13800000000`, AccountPwd: `x`, AccountType: 2}); res.Code != 0 || res.Message != `账号不能为空` {
		t.Fatalf(`空白账号应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	if res := svc.AddSysUser(ctx, kitrepository.SysUserDto{AccountNo: `blank01`, Phone: `  `, AccountPwd: `x`, AccountType: 2}); res.Code != 0 || res.Message != `手机号不能为空` {
		t.Fatalf(`空白手机号应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestAddSysUserTrimsAccount 账号首尾空白被去掉后落库，且能按去空白后的账号查到 by:Leftyer dt:2024-08-06 */
func TestAddSysUserTrimsAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	res := morekit.ManSysUserService().AddSysUser(ctx, kitrepository.SysUserDto{AccountNo: `  trim01  `, Phone: ` 13800000000 `, AccountPwd: `x`, AccountType: 2})
	if res.Code != 1 {
		t.Fatalf(`新增应成功，实际 %v`, res.Message)
	}
	list, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysUserDto{AccountNo: `trim01`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`按去空白账号应查到 1 条，实际 %d 条 err=%v`, len(list), err)
	}
	if list[0].Phone != `13800000000` {
		t.Fatalf(`手机号首尾空白未去掉: %q`, list[0].Phone)
	}
}

/** TestEditSysUserKeepsRootAccountType 保留账号不允许改 accounttype，否则降级后就能被删 by:Leftyer dt:2024-08-06 */
func TestEditSysUserKeepsRootAccountType(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := &kitrepository.SysUser{AccountNo: `root01`, Phone: `13800000001`, AccountPwd: `x`, AccountType: 1}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(ctx, root); err != nil {
		t.Fatalf(`写入超管失败: %v`, err)
	}
	svc := morekit.ManSysUserService()
	dto := kitrepository.SysUserDto{AccountNo: `root01`, AccountType: 2, IsActive: 1, Id: root.Id}
	if res := svc.EditSysUser(ctx, dto); res.Code != 0 || res.Message != `系统保留账号的账号类型不允许修改` {
		t.Fatalf(`降级超管应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	dto.AccountType = 1
	if res := svc.EditSysUser(ctx, dto); res.Code != 1 {
		t.Fatalf(`类型不变时应放行，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestBatchRemoveSysUserRejectsMissing 批量删除混进不存在的 id 必须报错，不能报“成功” by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysUserRejectsMissing(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `batch01`)
	res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{user.Id, `not-exist-id`})
	if res.Code != 0 {
		t.Fatalf(`含不存在 id 应报错，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	if res.Message != `有 1 个用户不存在或已删除，请刷新列表后重试` {
		t.Fatalf(`提示文案不对: %s`, res.Message)
	}
	saved, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil || saved == nil {
		t.Fatalf(`报错时不得删除任何用户: %v`, err)
	}
}
