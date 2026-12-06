/** kitlang_test.go 各平台安装目录候选与环境变量缺失时的兜底 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitlang"
)

/** TestKitLangGoInstallCandidates 候选路径不得含空串或残缺根，且都以 bin/go(.exe) 结尾 by:Leftyer dt:2024-08-06 */
func TestKitLangGoInstallCandidates(t *testing.T) {
	name := `go`
	if runtime.GOOS == `windows` {
		name += `.exe`
	}
	list := kitlang.GoInstallCandidates(name)
	if runtime.GOOS == `windows` && len(list) == 0 {
		t.Skip(`本机既无 LOCALAPPDATA 也无 ProgramFiles`)
	}
	for _, candidate := range list {
		if candidate == `` || runtime.GOOS == `windows` && strings.HasPrefix(candidate, string(filepath.Separator)) {
			t.Fatalf(`候选路径残缺: %q`, candidate)
		}
		if filepath.Base(candidate) != name {
			t.Fatalf(`候选文件名应为 %s，实际 %q`, name, candidate)
		}
	}
}

/** TestKitLangGoInstallCandidatesX86 Windows 下必须包含 Program Files (x86) 分支，32 位安装器只落在这里 by:Leftyer dt:2024-08-06 */
func TestKitLangGoInstallCandidatesX86(t *testing.T) {
	if runtime.GOOS != `windows` {
		t.Skip(`仅 Windows 校验`)
	}
	t.Setenv(`LOCALAPPDATA`, `C:\Users\x\AppData\Local`)
	t.Setenv(`ProgramFiles`, `C:\Program Files`)
	t.Setenv(`ProgramFiles(x86)`, `C:\Program Files (x86)`)
	list := kitlang.GoInstallCandidates(`go.exe`)
	if want := filepath.Join(`C:\Program Files (x86)`, `Go`, `bin`, `go.exe`); !slices.Contains(list, want) {
		t.Fatalf(`缺少 Program Files (x86) 候选: %v`, list)
	}
	if len(list) != 3 {
		t.Fatalf(`三个环境变量齐备时应给 3 个候选，实际 %d: %v`, len(list), list)
	}
}
