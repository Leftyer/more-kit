/* kittemplate_test.go 模板渲染落盘：自动建目录、原子替换、非法入参 by:Leftyer dt:2024-08-06 */

package kittemplate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

/* TestLoadTplCreateDir 输出目录不存在时自动创建并写入渲染结果 by:Leftyer dt:2024-08-06 */
func TestLoadTplCreateDir(t *testing.T) {
	root := t.TempDir()
	tplPath := filepath.Join(root, "tpl.tmpl")
	if err := os.WriteFile(tplPath, []byte("hello {{.Name}}"), 0o644); err != nil {
		t.Fatalf("准备模板失败: %v", err)
	}
	genPath := filepath.Join(root, "out", "deep", "a.txt")
	if err := LoadTpl(TmplConfig{TplPath: tplPath, GenPath: genPath, Meta: map[string]string{"Name": "more"}}); err != nil {
		t.Fatalf("渲染失败: %v", err)
	}
	data, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("读取产物失败: %v", err)
	}
	if string(data) != "hello more" {
		t.Fatalf("渲染结果错误: %q", string(data))
	}
}

/* TestLoadTplKeepOldFile 渲染失败时旧文件保持原样，不能被截断 by:Leftyer dt:2024-08-06 */
func TestLoadTplKeepOldFile(t *testing.T) {
	root := t.TempDir()
	tplPath := filepath.Join(root, "bad.tmpl")
	if err := os.WriteFile(tplPath, []byte("{{index .Bad 0}}"), 0o644); err != nil {
		t.Fatalf("准备模板失败: %v", err)
	}
	genPath := filepath.Join(root, "a.txt")
	if err := os.WriteFile(genPath, []byte("old"), 0o644); err != nil {
		t.Fatalf("准备旧文件失败: %v", err)
	}
	if err := LoadTpl(TmplConfig{TplPath: tplPath, GenPath: genPath, Meta: map[string]string{}}); err == nil {
		t.Fatalf("缺字段的模板应当报错")
	}
	data, err := os.ReadFile(genPath)
	if err != nil || string(data) != "old" {
		t.Fatalf("旧文件被破坏: %q %v", string(data), err)
	}
}

/* TestLoadTplEmptyPath 空路径直接报错，不落到 ParseFiles 的怪异提示上 by:Leftyer dt:2024-08-06 */
func TestLoadTplEmptyPath(t *testing.T) {
	if err := LoadTpl(TmplConfig{GenPath: "x.txt"}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空模板路径应报“不能为空”，实际 %v", err)
	}
	if err := LoadTpl(TmplConfig{TplPath: "x.tmpl"}); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Fatalf("空输出路径应报“不能为空”，实际 %v", err)
	}
}
