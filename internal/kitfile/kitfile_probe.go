/** kitfile_probe.go 普通文件存在性与项目文本类型探测 by:Leftyer dt:2024-08-06 */

package kitfile

import (
	"os"
	"path/filepath"
	"strings"
)

/** 允许读取和修改的项目文本文件扩展名 by:Leftyer dt:2024-08-06 */
var TextExts = map[string]struct{}{
	`.go`: {}, `.js`: {}, `.ts`: {}, `.tsx`: {}, `.jsx`: {}, `.py`: {},
	`.java`: {}, `.c`: {}, `.cpp`: {}, `.h`: {}, `.cs`: {}, `.rs`: {},
	`.php`: {}, `.rb`: {}, `.swift`: {}, `.kt`: {}, `.vue`: {}, `.sh`: {},
	`.yaml`: {}, `.yml`: {}, `.json`: {}, `.properties`: {}, `.toml`: {},
	`.ini`: {}, `.conf`: {}, `.cfg`: {}, `.xml`: {}, `.sql`: {},
	`.html`: {}, `.css`: {}, `.scss`: {}, `.env`: {},
	`.md`: {}, `.markdown`: {}, `.txt`: {}, `.log`: {}, `.csv`: {}, `.tsv`: {},
	`.bat`: {}, `.cmd`: {}, `.ps1`: {}, `.gradle`: {}, `.mod`: {},
}

/** 判断路径是否存在且不是目录 by:Leftyer dt:2024-08-06 */
func Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

/** 判断文件名是否属于允许修改的项目文本类型 by:Leftyer dt:2024-08-06 */
func IsTextFile(name string) bool {
	if name == `Dockerfile` || name == `Makefile` || strings.HasPrefix(name, `.env`) {
		return true
	}
	if strings.HasPrefix(name, `.`) && !strings.Contains(name[1:], `.`) {
		return true
	}
	_, ok := TextExts[strings.ToLower(filepath.Ext(name))]
	return ok
}
