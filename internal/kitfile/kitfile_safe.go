/* kitfile_safe.go 项目内普通文本文件的越界防护与二进制拒绝 by:Leftyer dt:2024-08-06 */

package kitfile

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

/* ReadProjectTextFile 解析真实路径并读取项目内的普通文本文件，maxBytes 为允许的最大字节数 by:Leftyer dt:2024-08-06 */
func ReadProjectTextFile(root, target string, maxBytes int64) ([]byte, os.FileMode, string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, 0, ``, err
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(root, target)
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, 0, ``, fmt.Errorf(`目标目录无效：%w`, err)
	}
	realPath, err := filepath.EvalSymlinks(target)
	if err != nil {
		return nil, 0, ``, fmt.Errorf(`目标文件不可访问：%w`, err)
	}
	rel, err := filepath.Rel(realRoot, realPath)
	if err != nil || rel == `.` || rel == `..` || strings.HasPrefix(rel, `..`+string(filepath.Separator)) {
		return nil, 0, ``, fmt.Errorf(`目标文件必须位于所选项目内`)
	}
	info, err := os.Stat(realPath)
	if err != nil || !info.Mode().IsRegular() {
		return nil, 0, ``, fmt.Errorf(`目标路径不是普通文件`)
	}
	if !IsTextFile(info.Name()) {
		return nil, 0, ``, fmt.Errorf(`目标文件类型或大小不受支持`)
	}
	/* maxBytes<=0 表示调用方不限制大小；否则任何正数字节都会被判超限，读不到文件 */
	if maxBytes > 0 && info.Size() > maxBytes {
		return nil, 0, ``, fmt.Errorf(`目标文件类型或大小不受支持`)
	}
	data, err := os.ReadFile(realPath)
	if err != nil {
		return nil, 0, ``, err
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, 0, ``, fmt.Errorf(`拒绝修改二进制文件`)
	}
	return data, info.Mode().Perm(), realPath, nil
}
