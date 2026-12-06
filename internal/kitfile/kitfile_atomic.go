/** kitfile_atomic.go 项目文件原子写入 by:Leftyer dt:2024-08-06 */

package kitfile

import (
	"fmt"
	"os"
	"path/filepath"
)

/** WriteAtomic 在同目录写入临时文件后原子替换目标，避免中途失败损坏原文件 by:Leftyer dt:2024-08-06 */
func WriteAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), `.morekit-write-*`)
	if err != nil {
		return fmt.Errorf(`在 %s 创建临时编辑文件: %w`, filepath.Dir(path), err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf(`设置临时文件 %s 的权限: %w`, tmpPath, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf(`写入临时文件 %s: %w`, tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf(`关闭临时文件 %s: %w`, tmpPath, err)
	}
	return os.Rename(tmpPath, path)
}
