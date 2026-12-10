/** morekit_Service_LoginTrim_test.go 登录标识去空白、改密空白口令与头像原子落盘的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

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
