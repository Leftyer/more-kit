/** morekit_Lang_test.go Go 工具链 PATH 与 GOROOT 查找顺序验证 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** 语言探测用例固定跑在 windows 分支上 by:Leftyer dt:2024-08-06 */
const langOSWindows = `windows`

/** writeFakeGo 创建仅供定位测试使用的平台 Go 可执行文件占位 by:Leftyer dt:2024-08-06 */
func writeFakeGo(t *testing.T, dir string) string {
	t.Helper()
	name := `go`
	if runtime.GOOS == langOSWindows {
		name += `.exe`
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(`test`), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

/** TestLangFindGoCommandPATH 验证 PATH 命中优先于 GOROOT by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandPATH(t *testing.T) {
	dir := t.TempDir()
	want := writeFakeGo(t, dir)
	t.Setenv(`PATH`, dir)
	t.Setenv(`GOROOT`, filepath.Join(t.TempDir(), `unused`))
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`PATH 查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandGOROOT 验证 PATH 未命中时读取显式 GOROOT by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandGOROOT(t *testing.T) {
	root := t.TempDir()
	want := writeFakeGo(t, filepath.Join(root, `bin`))
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, root)
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`GOROOT 查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandDefault 验证 PATH 与 GOROOT 未命中后使用 Windows 默认目录 by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandDefault(t *testing.T) {
	if runtime.GOOS != langOSWindows {
		t.Skip(`当前用例验证 Windows 默认目录分支`)
	}
	local := t.TempDir()
	want := writeFakeGo(t, filepath.Join(local, `Programs`, `Go`, `bin`))
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, ``)
	t.Setenv(`LOCALAPPDATA`, local)
	t.Setenv(`ProgramFiles`, ``)
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`默认目录查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandNotFound 验证全部未命中时返回包含 PATH 或 GOROOT 的错误 by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandNotFound(t *testing.T) {
	if runtime.GOOS != langOSWindows {
		t.Skip(`当前用例通过清空 Windows 环境变量构造全部未命中`)
	}
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, ``)
	t.Setenv(`LOCALAPPDATA`, ``)
	t.Setenv(`ProgramFiles`, ``)
	_, err := morekit.LangFindGoCommand()
	want := `未找到 Go，请确认已安装并加入 PATH 或设置 GOROOT`
	if err == nil || err.Error() != want {
		t.Fatalf(`全部未命中错误不符：got=%v want=%q`, err, want)
	}
}
