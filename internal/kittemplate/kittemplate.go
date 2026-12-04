/* kittemplate.go 模板加载 by:Leftyer dt:2025-11-01 */

package kittemplate

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
)

/* TmplConfig 模板配置（模板文件路径） by:Leftyer dt:2025-03-10 */
type TmplConfig struct {
	TplPath string
	GenPath string
	Meta    any
}

/* LoadTpl 按模板文件渲染一次并写入 GenPath（不做缓存，同名模板每次都会重新读盘） by:Leftyer dt:2026-12-04 */
func LoadTpl(model TmplConfig) error {
	if strings.TrimSpace(model.TplPath) == "" || strings.TrimSpace(model.GenPath) == "" {
		return fmt.Errorf("模板路径与输出路径不能为空")
	}
	tpl, err := template.ParseFiles(model.TplPath)
	if err != nil {
		return fmt.Errorf("加载模板 %s: %w", model.TplPath, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, model.Meta); err != nil {
		return fmt.Errorf("渲染模板 %s 失败: %w", model.TplPath, err)
	}
	/* 输出目录不存在时原来只报“打开文件失败”，这里按需建目录；写入走原子替换，中途失败不留半截文件 */
	dir := filepath.Dir(model.GenPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建输出目录 %s 失败: %w", dir, err)
	}
	if err := kitfile.WriteAtomic(model.GenPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", model.GenPath, err)
	}
	return nil
}
