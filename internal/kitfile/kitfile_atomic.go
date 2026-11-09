/* kitfile_atomic.go 项目文件原子写入 by:Leftyer dt:2026-11-09 */

package kitfile

import (
	"os"
	"path/filepath"
)

/** WriteAtomic 在同目录写入临时文件后原子替换目标，避免中途失败损坏原文件 */
func WriteAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".morecoder-edit-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
