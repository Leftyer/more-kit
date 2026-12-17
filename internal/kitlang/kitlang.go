/** kitlang.go 语言工具链可执行文件定位 by:Leftyer dt:2024-08-06 */

package kitlang

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/LeftyerPro/more-kit/internal/kitfile"
)

/** FindGoCommand 按 PATH、显式 GOROOT、平台常见目录顺序定位 Go，禁止读取编译期 GOROOT by:Leftyer dt:2024-08-06 */
func FindGoCommand() (string, error) {
	if path, err := exec.LookPath(`go`); err == nil {
		return path, nil
	}
	name := `go`
	if runtime.GOOS == `windows` {
		name += `.exe`
	}
	if root := strings.TrimSpace(os.Getenv(`GOROOT`)); root != `` {
		candidate := filepath.Join(root, `bin`, name)
		if kitfile.Exists(candidate) {
			return candidate, nil
		}
	}
	for _, candidate := range GoInstallCandidates(name) {
		if kitfile.Exists(candidate) {
			return candidate, nil
		}
	}
	return ``, fmt.Errorf(`未找到 Go，请确认已安装并加入 PATH 或设置 GOROOT`)
}
