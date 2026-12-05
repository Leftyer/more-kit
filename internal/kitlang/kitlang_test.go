/* kitlang_test.go 各平台安装目录候选与环境变量缺失时的兜底 by:Leftyer dt:2024-08-06 */

package kitlang

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

/* TestGoInstallCandidates 候选路径不得含空串或残缺根，且都以 bin/go(.exe) 结尾 by:Leftyer dt:2024-08-06 */
func TestGoInstallCandidates(t *testing.T) {
	list := GoInstallCandidates("go")
	if runtime.GOOS == "windows" && len(list) == 0 {
		t.Skip("本机既无 LOCALAPPDATA 也无 ProgramFiles，跳过")
	}
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	list = GoInstallCandidates(name)
	for _, candidate := range list {
		if candidate == "" || strings.HasPrefix(candidate, string(filepath.Separator)) && runtime.GOOS == "windows" {
			t.Fatalf("候选路径残缺: %q", candidate)
		}
		if filepath.Base(candidate) != name {
			t.Fatalf("候选文件名应为 %s，实际 %q", name, candidate)
		}
	}
}

/* TestGoInstallCandidatesWindowsX86 Windows 下必须包含 Program Files (x86) 分支，32 位安装器只落在这里 by:Leftyer dt:2024-08-06 */
func TestGoInstallCandidatesWindowsX86(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("仅 Windows 校验")
	}
	t.Setenv("LOCALAPPDATA", `C:\Users\x\AppData\Local`)
	t.Setenv("ProgramFiles", `C:\Program Files`)
	t.Setenv("ProgramFiles(x86)", `C:\Program Files (x86)`)
	list := GoInstallCandidates("go.exe")
	want := filepath.Join(`C:\Program Files (x86)`, "Go", "bin", "go.exe")
	found := false
	for _, candidate := range list {
		if candidate == want {
			found = true
		}
	}
	if !found {
		t.Fatalf("缺少 Program Files (x86) 候选: %v", list)
	}
	if len(list) != 3 {
		t.Fatalf("三个环境变量齐备时应给 3 个候选，实际 %d: %v", len(list), list)
	}
}
