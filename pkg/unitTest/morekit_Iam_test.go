/** morekit_Iam_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitencryption"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestEditSysUserRejectsDuplicatedAccount 改账号撞到别人要拒绝，否则两条同账号记录只有一条能登录 by:Leftyer dt:2024-08-06 */
func TestEditSysUserRejectsDuplicatedAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	kitSeedUser(t, `leftyer`)
	other := kitSeedUser(t, `other`)

	res := morekit.ManSysUserService().EditSysUser(ctx, kitrepository.SysUserDto{Id: other.Id, AccountNo: `leftyer`, IsActive: 1})
	if res.Code != 0 || !strings.Contains(res.Message, `账号已存在`) {
		t.Fatalf(`期望拒绝重名，实得 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysUserAcceptsOwnAccount 账号名保持自身原值不算重名，其余字段照常落库 by:Leftyer dt:2024-08-06 */
func TestEditSysUserAcceptsOwnAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `leftyer`)

	res := morekit.ManSysUserService().EditSysUser(ctx, kitrepository.SysUserDto{Id: user.Id, AccountNo: `leftyer`, IsActive: 1, Remark: `本人保存`})
	if res.Code != 1 {
		t.Fatalf(`期望保存成功，实得 msg=%s`, res.Message)
	}
	back, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if back.Remark != `本人保存` {
		t.Fatalf(`备注未落库: %q`, back.Remark)
	}
}

/** TestAddSysRolePermisRejectsDuplicate 同角色同菜单同操作只能一条，重复插会让权限计数翻倍 by:Leftyer dt:2024-08-06 */
func TestAddSysRolePermisRejectsDuplicate(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	roleId := seedRole(t, ctx, `role1`, `角色1`)
	svc := morekit.ManSysRolePermisService()
	dto := kitrepository.SysRolePermisDto{RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1}
	if res := svc.AddSysRolePermis(ctx, dto); res.Code != 1 {
		t.Fatalf(`首次新增失败: %s`, res.Message)
	}
	res := svc.AddSysRolePermis(ctx, dto)
	if res.Code != 0 || !strings.Contains(res.Message, `不能重复添加`) {
		t.Fatalf(`期望拒绝重复授权，实得 code=%v msg=%s`, res.Code, res.Message)
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(list) != 1 {
		t.Fatalf(`期望仅 1 条授权，实得 %d 条`, len(list))
	}
}

/** TestBatchAddSysRolePermisDedups 批内重复与库内已有都要跳过，只写真正新增的条数 by:Leftyer dt:2024-08-06 */
func TestBatchAddSysRolePermisDedups(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	roleId := seedRole(t, ctx, `role1`, `角色1`)
	svc := morekit.ManSysRolePermisService()
	if res := svc.AddSysRolePermis(ctx, kitrepository.SysRolePermisDto{
		RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1,
	}); res.Code != 1 {
		t.Fatalf(`预置授权失败: %s`, res.Message)
	}
	res := svc.BatchAddSysRolePermis(ctx, []kitrepository.SysRolePermisDto{
		{RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1}, /** 库内已有 */
		{RoleId: roleId, MenuId: `menu2`, ActionId: ``, ResourceType: 1},     /** 新增 */
		{RoleId: roleId, MenuId: `menu2`, ActionId: ``, ResourceType: 1},     /** 批内重复 */
	})
	if res.Code != 1 || !strings.Contains(res.Message, `共 1 条`) {
		t.Fatalf(`期望仅新增 1 条，实得 code=%v msg=%s`, res.Code, res.Message)
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(list) != 2 {
		t.Fatalf(`期望库内共 2 条授权，实得 %d 条`, len(list))
	}
}

/** TestUpAvatarRejectsOversize 头像超过 morekit.AvatarMaxBytes 必须拒绝，文案点明上限，避免 base64 把接口与界面拖死 by:Leftyer dt:2024-08-06 */
func TestUpAvatarRejectsOversize(t *testing.T) {
	withServiceDB(t)
	withAvatarCache(t)
	user := kitSeedUser(t, `avatar-big`)
	res := morekit.ManSysService().UpAvatar(kitrepository.SystemContext(context.Background()), user.Id, make([]byte, morekit.AvatarMaxBytes+1), `png`)
	if res.Code == 1 {
		t.Fatalf(`超过 %d 字节的头像应被拒绝`, morekit.AvatarMaxBytes)
	}
	if !strings.Contains(res.Message, fmt.Sprintf(`%d MB`, morekit.AvatarMaxBytes>>20)) {
		t.Fatalf(`错误文案应点明体积上限，实际 %s`, res.Message)
	}
}

/** TestUpAvatarAcceptsNormalSize 正常体积头像仍能落盘并回填字段 by:Leftyer dt:2024-08-06 */
func TestUpAvatarAcceptsNormalSize(t *testing.T) {
	withServiceDB(t)
	withAvatarCache(t)
	ctx := kitrepository.SystemContext(context.Background())
	user := kitSeedUser(t, `avatar-ok`)
	res := morekit.ManSysService().UpAvatar(ctx, user.Id, []byte(`png-bytes`), `PNG`)
	if res.Code != 1 {
		t.Fatalf(`正常头像应保存成功: %s`, res.Message)
	}
	got, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回查用户失败: %v`, err)
	}
	if got.Avatar != `/Avatar/`+user.Id+`.png` {
		t.Fatalf(`头像路径异常: %q`, got.Avatar)
	}
}

/** TestUpPwdRejectsSamePassword 新旧密码相同直接拒绝，免得白算一次 bcrypt by:Leftyer dt:2024-08-06 */
func TestUpPwdRejectsSamePassword(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	hash, err := kitencryption.BcryptHash(`pass-1234`)
	if err != nil {
		t.Fatalf(`造密码失败: %v`, err)
	}
	user := kitSeedUser(t, `pwd-same`)
	user.AccountPwd = hash
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Edit(ctx, user); err != nil {
		t.Fatalf(`写密码失败: %v`, err)
	}
	res := morekit.ManSysService().UpPwd(ctx, user.Id, `pass-1234`, `pass-1234`)
	if res.Code == 1 {
		t.Fatal(`新旧密码相同应被拒绝`)
	}
	if !strings.Contains(res.Message, `相同`) {
		t.Fatalf(`错误文案应点明相同，实际 %s`, res.Message)
	}
}

/** TestGetUserOrgListStableOrder 同一份数据多次查询顺序必须一致（orgMap 遍历无序，曾每次刷新都在跳） by:Leftyer dt:2024-08-06 */
func TestGetUserOrgListStableOrder(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	user := kitSeedUser(t, `org-order`)
	orgs := []*kitrepository.SysOrg{kitSeedOrg(t, `o1`, ``), kitSeedOrg(t, `o2`, ``), kitSeedOrg(t, `o3`, ``)}
	role := &kitrepository.SysRole{RoleCode: `r1`, RoleName: `角色1`, SortOrder: 1}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, role); err != nil {
		t.Fatalf(`造角色失败: %v`, err)
	}
	orgIds := []string{orgs[0].Id, orgs[1].Id, orgs[2].Id}
	if res := morekit.ManSysUserOrgRoleService().BindUserOrgRoles(ctx, user.Id, orgIds, []string{role.Id}); res.Code != 1 {
		t.Fatalf(`绑定失败: %s`, res.Message)
	}

	svc := morekit.ManSysService()
	first := svc.GetUserOrgList(ctx, user.Id)
	if first.Code != 1 {
		t.Fatalf(`查组织失败: %s`, first.Message)
	}
	want, ok := first.Data.([]kitrepository.SysOrgDto)
	if !ok || len(want) != 3 {
		t.Fatalf(`组织数量异常: %T len=%d`, first.Data, len(want))
	}
	for i := range 5 {
		res := svc.GetUserOrgList(ctx, user.Id)
		got, ok := res.Data.([]kitrepository.SysOrgDto)
		if !ok || len(got) != len(want) {
			t.Fatalf(`第 %d 次返回结构异常`, i)
		}
		for j := range want {
			if got[j].Id != want[j].Id {
				t.Fatalf(`第 %d 次顺序漂移: %s != %s`, i, got[j].Id, want[j].Id)
			}
		}
	}
}
