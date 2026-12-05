/* kitlang_go.go 各平台 Go 常见安装目录 by:Leftyer dt:2024-08-06 */

package kitlang

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

/* GoInstallCandidates 返回 PATH 与 GOROOT 均未命中时使用的平台安装路径；32 位安装器落在 Program Files (x86) by:Leftyer dt:2024-08-06 */
func GoInstallCandidates(name string) []string {
	switch runtime.GOOS {
	case "windows":
		var dirs []string
		/* LOCALAPPDATA 下是 Programs\Go，Program Files 系下是 Go */
		if local := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); local != "" {
			dirs = append(dirs, filepath.Join(local, "Programs", "Go", "bin", name))
		}
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			if root := strings.TrimSpace(os.Getenv(env)); root != "" {
				dirs = append(dirs, filepath.Join(root, "Go", "bin", name))
			}
		}
		return dirs
	case "darwin":
		return []string{
			filepath.Join("/usr/local/go/bin", name),
			filepath.Join("/opt/homebrew/bin", name),
			filepath.Join("/usr/local/bin", name),
		}
	default:
		return []string{
			filepath.Join("/usr/local/go/bin", name),
			filepath.Join("/usr/lib/go/bin", name),
			filepath.Join("/snap/bin", name),
		}
	}
}
