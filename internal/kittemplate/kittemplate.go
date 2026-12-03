/* kittemplate.go 模板加载 by:Leftyer dt:2025-11-01 */

package kittemplate

import (
	"bytes"
	"fmt"
	"os"
	"text/template"
)

/* TmplConfig 模板配置（模板文件路径） by:Leftyer dt:2025-03-10 */
type TmplConfig struct {
	TplPath string
	GenPath string
	Meta    any
}

/* LoadTpl 按模板文件渲染一次并写入 GenPath（不做缓存，同名模板每次都会重新读盘） by:Leftyer dt:2026-12-03 */
func LoadTpl(model TmplConfig) error {
	tpl, err := template.ParseFiles(model.TplPath)
	if err != nil {
		return fmt.Errorf("加载模板 %s: %w", model.TplPath, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, model.Meta); err != nil {
		return fmt.Errorf("渲染模板 %s 失败: %w", model.TplPath, err)
	}
	if err := os.WriteFile(model.GenPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", model.GenPath, err)
	}
	return nil
}
