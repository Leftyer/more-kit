/** kit_device_lang_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitdevice"
	"github.com/LeftyerPro/more-kit/internal/kitlang"
)

/** TestKitDeviceListNoDup IP / MAC 列表不得含重复项 by:Leftyer dt:2024-08-06 */
func TestKitDeviceListNoDup(t *testing.T) {
	for _, list := range [][]string{kitdevice.GetIPList(), kitdevice.GetMACList()} {
		seen := make(map[string]struct{}, len(list))
		for _, v := range list {
			if _, ok := seen[v]; ok {
				t.Fatalf(`存在重复项: %s`, v)
			}
			seen[v] = struct{}{}
		}
	}
}

/** TestKitDeviceIDStable 同一台机器多次取标识必须一致 by:Leftyer dt:2024-08-06 */
func TestKitDeviceIDStable(t *testing.T) {
	first := kitdevice.GetDeviceId()
	if first == `` {
		t.Skip(`本机 HostID 与 MAC 均不可得`)
	}
	if second := kitdevice.GetDeviceId(); second != first {
		t.Fatalf(`设备标识不稳定: %s != %s`, first, second)
	}
	if kitdevice.GetDeviceName() == `` && kitdevice.GetDeviceInfo() == nil {
		t.Fatal(`有标识时 GetDeviceInfo 不应返回 nil`)
	}
}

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
