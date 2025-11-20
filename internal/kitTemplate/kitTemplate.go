/*
 * kitTemplate.go Template-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitTemplate

import (
	"bytes"
	"fmt"
	"os"
	"text/template"
)

/* Template-Config by:Leftyer dt:2025-03-10 */
type TmplConfig struct {
	TplPath string
	GenPath string
	Meta    any
}

/* Template-LoadTpl by:Leftyer dt:2025-03-10 */
func LoadTpl(model TmplConfig) error {
	tpl := template.Must(template.ParseFiles(model.TplPath))
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, model.Meta); err != nil {
		return fmt.Errorf("template render failed: %w", err)
	}
	if err := os.WriteFile(model.GenPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("generate failed: %w", err)
	}
	return nil
}
