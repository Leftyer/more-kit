/* kitfile_probe.go 普通文件存在性与项目文本类型探测 by:Leftyer dt:2024-08-06 */

package kitfile

import (
	"os"
	"path/filepath"
	"strings"
)

/* TextExts 允许读取和修改的项目文本文件扩展名 */
var TextExts = map[string]bool{
	`.go`: true, `.js`: true, `.ts`: true, `.tsx`: true, `.jsx`: true, `.py`: true,
	`.java`: true, `.c`: true, `.cpp`: true, `.h`: true, `.cs`: true, `.rs`: true,
	`.php`: true, `.rb`: true, `.swift`: true, `.kt`: true, `.vue`: true, `.sh`: true,
	`.yaml`: true, `.yml`: true, `.json`: true, `.properties`: true, `.toml`: true,
	`.ini`: true, `.conf`: true, `.cfg`: true, `.xml`: true, `.sql`: true,
	`.html`: true, `.css`: true, `.scss`: true, `.env`: true,
	/* 文档与脚本：项目说明、笔记、构建脚本同样是纯文本，缺了这些 .md/.txt 会被当成"不受支持" */
	`.md`: true, `.markdown`: true, `.txt`: true, `.log`: true, `.csv`: true, `.tsv`: true,
	`.bat`: true, `.cmd`: true, `.ps1`: true, `.gradle`: true, `.mod`: true,
}

/* Exists 判断路径是否存在且不是目录 by:Leftyer dt:2024-08-06 */
func Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

/* IsTextFile 判断文件名是否属于允许修改的项目文本类型 by:Leftyer dt:2024-08-06 */
func IsTextFile(name string) bool {
	if name == `Dockerfile` || name == `Makefile` || strings.HasPrefix(name, `.env`) {
		return true
	}
	/* .gitignore / .npmrc / .editorconfig 这类无扩展名点文件同样是文本配置 */
	if strings.HasPrefix(name, `.`) && !strings.Contains(name[1:], `.`) {
		return true
	}
	return TextExts[strings.ToLower(filepath.Ext(name))]
}
