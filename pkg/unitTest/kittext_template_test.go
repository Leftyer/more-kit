/** kittext_template_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kittemplate"
	"github.com/LeftyerPro/more-kit/internal/kittextedit"
)

/** projTwo 两个文件各改一处的标准修改单 by:Leftyer dt:2024-08-06 */
const projTwo = `{"files":[{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},{"path":"b.go","edits":[{"mode":"replace","old":"listen(8090)","new":"listen(8080)"}]}]}`

/** TestKitTextEditParseProjectForms 验证单文件与多文件两种形态的解析与互斥约束 by:Leftyer dt:2024-08-06 */
func TestKitTextEditParseProjectForms(t *testing.T) {
	single, err := kittextedit.ParseProject(`{"edits":[{"mode":"replace","old":"8090","new":"8080"}]}`)
	if err != nil || len(single) != 1 || single[0].Path != `` || len(single[0].Edits) != 1 {
		t.Fatalf(`单文件形态结果不符合约定：%+v %v`, single, err)
	}
	multi, err := kittextedit.ParseProject(`{"files":[{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},{"path":"b.go","edits":[{"mode":"replace","old":"listen(8090)","new":"listen(8080)"}]}]}`)
	if err != nil || len(multi) != 2 || multi[0].Path != `a.go` || multi[1].Path != `b.go` {
		t.Fatalf(`多文件形态结果不符合约定：%+v %v`, multi, err)
	}
	if _, err := kittextedit.ParseProject(`{"edits":[{"old":"x","new":"y"}],"files":[{"path":"a","edits":[]}]}`); err == nil {
		t.Fatal(`edits 与 files 同时出现必须被拒绝`)
	}
	if _, err := kittextedit.ParseProject(`{"files":[{"edits":[]}]}`); err == nil {
		t.Fatal(`files 条目缺少 path 必须被拒绝`)
	}
}

/** TestKitTextEditApplyProjectTwoPhase 全部锚点核对通过才写盘，任一失败不产生任何变更 by:Leftyer dt:2024-08-06 */
func TestKitTextEditApplyProjectTwoPhase(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatalf(`准备文件 %s 失败：%v`, name, err)
		}
	}
	write(`a.go`, "port = 8090\n")
	write(`b.go`, "listen(8090)\n")
	entries, err := kittextedit.ParseProject(projTwo)
	if err != nil {
		t.Fatalf(`解析失败：%v`, err)
	}
	if changed, err := kittextedit.ApplyProject(root, entries, 1<<20); err != nil || len(changed) != 2 {
		t.Fatalf(`应变更 2 个文件，实际 %v %v`, changed, err)
	}
	for name, want := range map[string]string{`a.go`: "port = 8080\n", `b.go`: "listen(8080)\n"} {
		if data, _ := os.ReadFile(filepath.Join(root, name)); string(data) != want {
			t.Fatalf(`文件 %s 内容错误：got %q want %q`, name, data, want)
		}
	}
	write(`a.go`, "port = 8090\n")
	broken, _ := kittextedit.ParseProject(`{"files":[{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},{"path":"b.go","edits":[{"mode":"replace","old":"不存在锚点","new":"x"}]}]}`)
	if _, err := kittextedit.ApplyProject(root, broken, 1<<20); err == nil {
		t.Fatal(`锚点错误必须整体失败`)
	}
	if data, _ := os.ReadFile(filepath.Join(root, `a.go`)); string(data) != "port = 8090\n" {
		t.Fatalf(`两阶段语义被破坏：失败时 a.go 仍被写入 %q`, data)
	}
	if err := kittextedit.ValidateProject(root, entries, 1<<20); err != nil {
		t.Fatalf(`应用成功后试运行必须通过：%v`, err)
	}
}

/** TestKitTextEditParseProjectRejectsDuplicate 同一文件在 files 里出现两次必须拒绝，否则后一份会覆盖前一份 by:Leftyer dt:2024-08-06 */
func TestKitTextEditParseProjectRejectsDuplicate(t *testing.T) {
	if _, err := kittextedit.ParseProject(`{"files":[{"path":"a.go","edits":[{"mode":"replace","old":"x","new":"y"}]},{"path":"./A.GO","edits":[{"mode":"replace","old":"y","new":"z"}]}]}`); err == nil {
		t.Fatal(`重复目标文件必须被拒绝`)
	}
}

/** TestKitTextEditAppendInnerMatch 追加块在文件中间出现时仍要追加到末尾，不能当成已应用 by:Leftyer dt:2024-08-06 */
func TestKitTextEditAppendInnerMatch(t *testing.T) {
	edits, err := kittextedit.Parse(`{"edits":[{"mode":"append","new":"return nil"}]}`)
	if err != nil {
		t.Fatalf(`解析失败：%v`, err)
	}
	text, changed, err := kittextedit.Apply([]byte("func a() {\n\treturn nil\n}\n"), edits)
	if err != nil || changed != 1 {
		t.Fatalf(`中间命中不应视为已追加: changed=%d err=%v`, changed, err)
	}
	if want := "func a() {\n\treturn nil\n}\n\nreturn nil\n"; text != want {
		t.Fatalf(`追加结果 %q 期望 %q`, text, want)
	}
}

/** TestKitTextEditAppendEmptyFile 空文件追加不顶出空行，非空文件前后各留一空行，重复追加幂等 by:Leftyer dt:2024-08-06 */
func TestKitTextEditAppendEmptyFile(t *testing.T) {
	edits, err := kittextedit.Parse(`{"edits":[{"mode":"append","new":"func Extra() {}"}]}`)
	if err != nil {
		t.Fatalf(`解析失败：%v`, err)
	}
	for content, want := range map[string]string{``: "func Extra() {}\n", "\n": "func Extra() {}\n", "package a\n": "package a\n\nfunc Extra() {}\n"} {
		if text, changed, err := kittextedit.Apply([]byte(content), edits); err != nil || changed != 1 || text != want {
			t.Fatalf(`输入 %q 追加结果 %q（changed=%d err=%v），期望 %q`, content, text, changed, err, want)
		}
	}
	if _, changed, err := kittextedit.Apply([]byte("func Extra() {}\n"), edits); err != nil || changed != 0 {
		t.Fatalf(`重复追加应幂等: changed=%d err=%v`, changed, err)
	}
}

/** TestKitTemplateCreateDir 输出目录不存在时自动创建并写入渲染结果 by:Leftyer dt:2024-08-06 */
func TestKitTemplateCreateDir(t *testing.T) {
	root := t.TempDir()
	tplPath := filepath.Join(root, `tpl.tmpl`)
	if err := os.WriteFile(tplPath, []byte(`hello {{.Name}}`), 0o644); err != nil {
		t.Fatalf(`准备模板失败: %v`, err)
	}
	genPath := filepath.Join(root, `out`, `deep`, `a.txt`)
	if err := kittemplate.LoadTpl(kittemplate.TmplConfig{TplPath: tplPath, GenPath: genPath, Meta: map[string]string{`Name`: `more`}}); err != nil {
		t.Fatalf(`渲染失败: %v`, err)
	}
	if data, err := os.ReadFile(genPath); err != nil || string(data) != `hello more` {
		t.Fatalf(`渲染结果错误: %q %v`, data, err)
	}
}

/** TestKitTemplateKeepOldFile 渲染失败时旧文件保持原样，不能被截断 by:Leftyer dt:2024-08-06 */
func TestKitTemplateKeepOldFile(t *testing.T) {
	root := t.TempDir()
	tplPath, genPath := filepath.Join(root, `bad.tmpl`), filepath.Join(root, `a.txt`)
	if err := os.WriteFile(tplPath, []byte(`{{index .Bad 0}}`), 0o644); err != nil {
		t.Fatalf(`准备模板失败: %v`, err)
	}
	if err := os.WriteFile(genPath, []byte(`old`), 0o644); err != nil {
		t.Fatalf(`准备旧文件失败: %v`, err)
	}
	if err := kittemplate.LoadTpl(kittemplate.TmplConfig{TplPath: tplPath, GenPath: genPath, Meta: map[string]string{}}); err == nil {
		t.Fatal(`缺字段的模板应当报错`)
	}
	if data, err := os.ReadFile(genPath); err != nil || string(data) != `old` {
		t.Fatalf(`旧文件被破坏: %q %v`, data, err)
	}
}

/** TestKitTemplateEmptyPath 空路径直接报错，不落到 ParseFiles 的怪异提示上 by:Leftyer dt:2024-08-06 */
func TestKitTemplateEmptyPath(t *testing.T) {
	for _, cfg := range []kittemplate.TmplConfig{{GenPath: `x.txt`}, {TplPath: `x.tmpl`}} {
		if err := kittemplate.LoadTpl(cfg); err == nil || !strings.Contains(err.Error(), `不能为空`) {
			t.Fatalf(`%+v 应报不能为空，实际 %v`, cfg, err)
		}
	}
}
