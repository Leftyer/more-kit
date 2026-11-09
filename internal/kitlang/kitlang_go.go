/* kitlang_go.go 各平台 Go 常见安装目录 by:Leftyer dt:2026-11-09 */

package kitlang

import (
	"os"
	"path/filepath"
	"runtime"
)

/** GoInstallCandidates 返回 PATH 与 GOROOT 均未命中时使用的平台安装路径 */
func GoInstallCandidates(name string) []string {
	switch runtime.GOOS {
	case "windows":
		var dirs []string
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dirs = append(dirs, filepath.Join(local, "Programs", "Go", "bin", name))
		}
		if program := os.Getenv("ProgramFiles"); program != "" {
			dirs = append(dirs, filepath.Join(program, "Go", "bin", name))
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
