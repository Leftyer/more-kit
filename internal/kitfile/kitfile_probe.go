/* kitfile_probe.go 普通文件存在性与项目文本类型探测 by:Leftyer dt:2026-11-09 */

package kitfile

import (
	"os"
	"path/filepath"
	"strings"
)

/** TextExts 允许读取和修改的项目文本文件扩展名 */
var TextExts = map[string]bool{
	".go": true, ".js": true, ".ts": true, ".tsx": true, ".jsx": true, ".py": true,
	".java": true, ".c": true, ".cpp": true, ".h": true, ".cs": true, ".rs": true,
	".php": true, ".rb": true, ".swift": true, ".kt": true, ".vue": true, ".sh": true,
	".yaml": true, ".yml": true, ".json": true, ".properties": true, ".toml": true,
	".ini": true, ".conf": true, ".cfg": true, ".xml": true, ".sql": true,
	".html": true, ".css": true, ".scss": true, ".env": true,
}

/** Exists 判断路径是否存在且不是目录 */
func Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

/** IsTextFile 判断文件名是否属于允许修改的项目文本类型 */
func IsTextFile(name string) bool {
	if name == "Dockerfile" || name == "Makefile" || strings.HasPrefix(name, ".env") {
		return true
	}
	return TextExts[strings.ToLower(filepath.Ext(name))]
}
