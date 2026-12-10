/** morekit_Iam_test.go 账号生命周期兜底：头像体积、改密同值、用户组织列表顺序 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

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
