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

/* LoadTpl 解析并缓存模板文件 by:Leftyer dt:2025-03-10 */
func LoadTpl(model TmplConfig) error {
	tpl, err := template.ParseFiles(model.TplPath)
	if err != nil {
		return fmt.Errorf("加载模板 %s: %w", model.TplPath, err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, model.Meta); err != nil {
		return fmt.Errorf("template render failed: %w", err)
	}
	if err := os.WriteFile(model.GenPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("generate failed: %w", err)
	}
	return nil
}
