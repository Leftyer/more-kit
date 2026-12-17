/** service_user_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitencryption"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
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

/** kitBindRows 取某用户当前全部绑定，返回 "org|role" 集合 by:Leftyer dt:2024-08-06 */
func kitBindRows(t *testing.T, userId string) map[string]bool {
	t.Helper()
	list, err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).GetList(kitrepository.SystemContext(context.Background()), kitrepository.SysUserOrgRoleDto{UserId: userId})
	if err != nil {
		t.Fatalf(`查询绑定失败: %v`, err)
	}
	rows := make(map[string]bool, len(list))
	for _, uor := range list {
		rows[uor.OrgId+`|`+uor.RoleId] = true
	}
	return rows
}

/** TestEditSysUserOrgRoleKeepsUnsetFields 只改 orgId 时 userId/roleId 必须保留 by:Leftyer dt:2024-08-06 */
func TestEditSysUserOrgRoleKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	uor := &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: `o1`, RoleId: `r1`}
	if err := repo.Add(ctx, uor); err != nil {
		t.Fatalf(`写入绑定失败: %v`, err)
	}
	dto := kitrepository.SysUserOrgRoleDto{OrgId: `o2`, Id: uor.Id}
	if res := morekit.ManSysUserOrgRoleService().EditSysUserOrgRole(ctx, dto); res.Code != 1 {
		t.Fatalf(`编辑失败: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysUserOrgRoleDto{Id: uor.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if got.OrgId != `o2` || got.UserId != `u1` || got.RoleId != `r1` {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestBindUserOrgRolesReplacesAndDedupes 重绑按笛卡尔积替换旧行，重复入参不得插重 by:Leftyer dt:2024-08-06 */
func TestBindUserOrgRolesReplacesAndDedupes(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	if res := svc.BindUserOrgRoles(ctx, `u1`, []string{`o1`, `o2`}, []string{`r1`}); res.Code != 1 {
		t.Fatalf(`首轮绑定失败: %s`, res.Message)
	}
	if rows := kitBindRows(t, `u1`); len(rows) != 2 {
		t.Fatalf(`应绑 2 条，实际 %d`, len(rows))
	}
	if res := svc.BindUserOrgRoles(ctx, `u1`, []string{`o1`, `o1`}, []string{`r1`, `r2`}); res.Code != 1 {
		t.Fatalf(`二轮绑定失败: %s`, res.Message)
	}
	rows := kitBindRows(t, `u1`)
	if len(rows) != 2 || !rows[`o1|r1`] || !rows[`o1|r2`] {
		t.Fatalf(`重绑结果错误: %v`, rows)
	}
	if res := svc.BindUserOrgRoles(ctx, `u1`, []string{`o1`}, []string{`r1`, `r2`}); res.Code != 1 {
		t.Fatalf(`三轮绑定失败: %s`, res.Message)
	}
	if again := kitBindRows(t, `u1`); len(again) != 2 {
		t.Fatalf(`无变更时不得插重，实际 %d 条`, len(again))
	}
}

/** TestBatchAddSysUserOrgRoleSkipsDuplicates 批量新增批内去重，且与已有绑定比对不重复插 by:Leftyer dt:2024-08-06 */
func TestBatchAddSysUserOrgRoleSkipsDuplicates(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	dtos := []kitrepository.SysUserOrgRoleDto{
		{UserId: `u1`, OrgId: `o1`, RoleId: `r1`},
		{UserId: `u1`, OrgId: `o1`, RoleId: `r1`},
		{UserId: `u1`, OrgId: `o2`, RoleId: `r1`},
	}
	if res := svc.BatchAddSysUserOrgRole(ctx, dtos); res.Code != 1 {
		t.Fatalf(`批量新增失败: %s`, res.Message)
	}
	if rows := kitBindRows(t, `u1`); len(rows) != 2 {
		t.Fatalf(`批内去重后应 2 条，实际 %d`, len(rows))
	}
	if res := svc.BatchAddSysUserOrgRole(ctx, dtos); res.Code != 1 {
		t.Fatalf(`二次批量新增失败: %s`, res.Message)
	}
	if rows := kitBindRows(t, `u1`); len(rows) != 2 {
		t.Fatalf(`已有绑定不得重复插，实际 %d 条`, len(rows))
	}
}

/** TestClearByUserRemovesAll 一次清空该用户全部绑定，不碰他人 by:Leftyer dt:2024-08-06 */
func TestClearByUserRemovesAll(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysUserOrgRoleService()
	repo := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, u := range []string{`u1`, `u1`, `u2`} {
		if err := repo.Add(ctx, &kitrepository.SysUserOrgRole{UserId: u, OrgId: `o1`, RoleId: u + `r`}); err != nil {
			t.Fatalf(`写入绑定失败: %v`, err)
		}
	}
	if res := svc.ClearByUser(ctx, `u1`); res.Code != 1 {
		t.Fatalf(`清空失败: %s`, res.Message)
	}
	if rows := kitBindRows(t, `u1`); len(rows) != 0 {
		t.Fatalf(`u1 应清空，剩余 %d`, len(rows))
	}
	if rows := kitBindRows(t, `u2`); len(rows) != 1 {
		t.Fatalf(`u2 不得受影响，实际 %d`, len(rows))
	}
}

/** kitSeedLoginUser 造一个带 bcrypt 口令的启用用户 by:Leftyer dt:2024-08-06 */
func kitSeedLoginUser(t *testing.T, accountNo string) (*kitrepository.SysUser, string) {
	t.Helper()
	hash, err := kitencryption.BcryptHash(`pass-1234`)
	if err != nil {
		t.Fatalf(`造密码失败: %v`, err)
	}
	user := kitSeedUser(t, accountNo)
	user.AccountPwd = hash
	user.IsActive = 1
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(kitrepository.SystemContext(context.Background()), user); err != nil {
		t.Fatalf(`写密码失败: %v`, err)
	}
	return user, `pass-1234`
}

/** TestLoginTrimsAccountNo 账号带首尾空格仍能登录，纯空格按空账号拒绝 by:Leftyer dt:2024-08-06 */
func TestLoginTrimsAccountNo(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	_, pwd := kitSeedLoginUser(t, `login-trim`)
	res := morekit.ManSysService().LoginAsync(ctx, kitrepository.SysUserQuery{AccountNo: `  login-trim  `, AccountPwd: pwd})
	if res.Code != 1 {
		t.Fatalf(`带空白账号应登录成功，实际 %s`, res.Message)
	}
	res = morekit.ManSysService().LoginAsync(ctx, kitrepository.SysUserQuery{AccountNo: `   `, AccountPwd: pwd})
	if res.Code != 0 || res.Message != `账号不能为空` {
		t.Fatalf(`纯空格账号应报账号为空，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestUpPwdRejectsBlankPassword 全空格新密码会被拒绝，避免改完自己都登不进 by:Leftyer dt:2024-08-06 */
func TestUpPwdRejectsBlankPassword(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user, pwd := kitSeedLoginUser(t, `pwd-blank`)
	res := morekit.ManSysService().UpPwd(ctx, user.Id, pwd, `   `)
	if res.Code != 0 || !strings.Contains(res.Message, `空白`) {
		t.Fatalf(`全空格新密码应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestUpAvatarNoTempLeft 头像落盘后目录里不能残留临时文件，且内容与入参一致 by:Leftyer dt:2024-08-06 */
func TestUpAvatarNoTempLeft(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	withAvatarCache(t)
	user := kitSeedUser(t, `avatar-atomic`)
	if res := morekit.ManSysService().UpAvatar(ctx, user.Id, []byte(`img-bytes`), `.webp`); res.Code != 1 {
		t.Fatalf(`头像应保存成功: %s`, res.Message)
	}
	dir := filepath.Join(morekit.CachePath, `Avatar`)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf(`读头像目录失败: %v`, err)
	}
	var files []string
	for _, e := range entries {
		files = append(files, e.Name())
	}
	if len(files) != 1 || files[0] != user.Id+`.webp` {
		t.Fatalf(`头像目录应只有成品文件，实际 %v`, files)
	}
	data, err := os.ReadFile(filepath.Join(dir, user.Id+`.webp`))
	if err != nil || string(data) != `img-bytes` {
		t.Fatalf(`头像内容不对: %q %v`, string(data), err)
	}
}
