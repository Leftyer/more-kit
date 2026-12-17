/** morekit_Avatar_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** prepareAvatarDir 准备独立缓存目录并写入一张测试头像 by:Leftyer dt:2024-08-06 */
func prepareAvatarDir(t *testing.T) {
	t.Helper()
	dir := filepath.Join(tmp, `avatar`, strings.NewReplacer(`/`, `_`).Replace(t.Name()))
	if err := os.MkdirAll(filepath.Join(dir, `Avatar`), 0o755); err != nil {
		t.Fatalf(`创建头像目录失败: %v`, err)
	}
	if err := os.WriteFile(filepath.Join(dir, `Avatar`, `u1.png`), []byte(`png-bytes`), 0o644); err != nil {
		t.Fatalf(`写入测试头像失败: %v`, err)
	}
	morekit.CachePath = dir
}

/** TestGetAvatar 库内路径与纯文件名可用，越界、空名与不存在用户被拒 by:Leftyer dt:2024-08-06 */
func TestGetAvatar(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `avatarread`)
	cache := withAvatarCache(t)
	dir := filepath.Join(cache, `Avatar`)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf(`创建头像目录失败: %v`, err)
	}
	if err := os.WriteFile(filepath.Join(dir, user.Id+`.png`), []byte(`png-bytes`), 0o644); err != nil {
		t.Fatalf(`写入测试头像失败: %v`, err)
	}
	service := morekit.ManSysService()
	cases := []struct {
		name string
		in   string
		code float64
	}{
		{`库内路径`, `/Avatar/` + user.Id + `.png`, 1},
		{`纯文件名`, user.Id + `.png`, 1},
		{`上级穿越`, `/Avatar/../../` + user.Id + `.png`, 0},
		{`空文件名`, ``, 0},
		{`用户不存在`, `/Avatar/01a02a00-0000-7000-8000-000000000000.png`, 0},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			result := service.GetAvatar(ctx, item.in)
			if result.Code != item.code {
				t.Fatalf(`GetAvatar(%q) code=%v, want %v, message=%s`, item.in, result.Code, item.code, result.Message)
			}
			if item.code == 1 {
				text, _ := result.Data.(string)
				if !strings.HasPrefix(text, `data:image/png;base64,`) {
					t.Fatalf(`返回值不是 data-uri: %v`, result.Data)
				}
			}
		})
	}
}

/** TestUpAvatarRejectExt 非白名单扩展名与路径穿越一律拒绝 by:Leftyer dt:2024-08-06 */
func TestUpAvatarRejectExt(t *testing.T) {
	prepareAvatarDir(t)
	service := morekit.ManSysService()
	for _, ext := range []string{`.sh`, `.png/../../evil`, ``} {
		if result := service.UpAvatar(kitrepository.SystemContext(context.Background()), `u1`, []byte(`x`), ext); result.Code != 0 {
			t.Fatalf(`扩展名 %q 应被拒绝，实际 code=%v`, ext, result.Code)
		}
	}
}

/** withAvatarCache 把缓存根指向临时目录，测试结束复原 by:Leftyer dt:2024-08-06 */
func withAvatarCache(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	prev := morekit.CachePath
	morekit.SetCachePath(dir)
	t.Cleanup(func() { morekit.SetCachePath(prev) })
	return dir
}

/** TestUpAvatarRejectsTraversal userId 带路径分隔符时必须在落盘前被拒，文件不能写到缓存目录外 by:Leftyer dt:2024-08-06 */
func TestUpAvatarRejectsTraversal(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cache := withAvatarCache(t)
	for _, id := range []string{`../escape`, `a\b`, `a/b`, `..`} {
		if res := morekit.ManSysService().UpAvatar(ctx, id, []byte(`png`), `.png`); res.Code == 1 {
			t.Fatalf(`userId %q 应被拒绝`, id)
		}
	}
	if _, err := os.Stat(filepath.Join(cache, `escape.png`)); err == nil {
		t.Fatal(`非法 userId 不应在缓存目录留下文件`)
	}
}

/** TestUpAvatarUnknownUserNoFile 用户不存在时不能先落盘，避免留下孤儿头像文件 by:Leftyer dt:2024-08-06 */
func TestUpAvatarUnknownUserNoFile(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cache := withAvatarCache(t)
	if res := morekit.ManSysService().UpAvatar(ctx, `nouser01`, []byte(`png`), `png`); res.Code == 1 {
		t.Fatalf(`不存在的用户应失败: %s`, res.Message)
	}
	if _, err := os.Stat(filepath.Join(cache, `Avatar`, `nouser01.png`)); err == nil {
		t.Fatal(`用户不存在却写了头像文件`)
	}
}

/** TestUpAvatarSizeBoundary 以 morekit.AvatarMaxBytes 为唯一档位：等值放行，多 1 字节拒绝 by:Leftyer dt:2024-08-06 */
func TestUpAvatarSizeBoundary(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	withAvatarCache(t)
	user := kitSeedUser(t, `avatarsize`)
	if res := morekit.ManSysService().UpAvatar(ctx, user.Id, make([]byte, morekit.AvatarMaxBytes), `.png`); res.Code != 1 {
		t.Fatalf(`等值 %d 字节应放行: %s`, morekit.AvatarMaxBytes, res.Message)
	}
	if res := morekit.ManSysService().UpAvatar(ctx, user.Id, make([]byte, morekit.AvatarMaxBytes+1), `.png`); res.Code == 1 {
		t.Fatalf(`超 1 字节应拒绝，实际通过`)
	}
}

/** TestUpAvatarWritesForRealUser 正常用户写头像：扩展名补点、文件落盘、user.Avatar 回填 by:Leftyer dt:2024-08-06 */
func TestUpAvatarWritesForRealUser(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cache := withAvatarCache(t)
	user := kitSeedUser(t, `avataruser`)
	res := morekit.ManSysService().UpAvatar(ctx, user.Id, []byte(`png-bytes`), `PNG`)
	if res.Code != 1 {
		t.Fatalf(`写头像失败: %s`, res.Message)
	}
	if _, err := os.Stat(filepath.Join(cache, `Avatar`, user.Id+`.png`)); err != nil {
		t.Fatalf(`头像文件未落盘: %v`, err)
	}
	seeded, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if seeded.Avatar != `/Avatar/`+user.Id+`.png` {
		t.Fatalf(`Avatar=%q`, seeded.Avatar)
	}
}

/** 测试固定日期，避免用 time.Now 造成跨天断言漂移 by:Leftyer dt:2024-08-06 */
const dateTestDay = `2024-08-06`

/** TestUnit-DateFormatDay by:Leftyer dt:2024-08-06 */
func TestDateFormatDay(t *testing.T) {
	fmt.Println(`========== TestDateFormatDay Begin ==========`)
	cases := []struct{ in, want string }{
		{``, ``},
		{`2024-08-06T14:23:45Z`, dateTestDay},
		{dateTestDay, dateTestDay},
		{`2024-08`, `2024-08`},
	}
	for _, c := range cases {
		got := morekit.DateFormatDay(c.in)
		fmt.Println(`Input:=>`+c.in, `Output:=>`+got)
		if got != c.want {
			t.Fatalf(`want %q, got %q`, c.want, got)
		}
	}
	fmt.Println(`========== TestDateFormatDay End ==========`)
}

/** TestBenchmark-DateFormatDay by:Leftyer dt:2024-08-06 */
func BenchmarkDateFormatDay(b *testing.B) {
	fmt.Println(`========== BenchmarkDateFormatDay Begin ==========`)
	in := `2024-08-06T15:04:05.999999999Z`
	for b.Loop() {
		_ = morekit.DateFormatDay(in)
	}
	fmt.Println(`========== BenchmarkDateFormatDay End ==========`)
}
