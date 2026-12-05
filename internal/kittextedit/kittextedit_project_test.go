/* kittextedit_project_test.go 多文件动态修改单的解析、试运行与两阶段应用验证 by:Leftyer dt:2024-08-06 */

package kittextedit

import (
	"os"
	"path/filepath"
	"testing"
)

/* TestParseProjectForms 验证单文件与多文件两种形态的解析与互斥约束 by:Leftyer dt:2024-08-06 */
func TestParseProjectForms(t *testing.T) {
	single, err := ParseProject(`{"edits":[{"mode":"replace","old":"8090","new":"8080"}]}`)
	if err != nil {
		t.Fatalf("单文件形态解析失败：%v", err)
	}
	if len(single) != 1 || single[0].Path != "" || len(single[0].Edits) != 1 {
		t.Fatalf("单文件形态结果不符合约定：%+v", single)
	}
	multi, err := ParseProject(
		`{"files":[{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},` +
			`{"path":"b.go","edits":[{"mode":"replace","old":"listen(8090)","new":"listen(8080)"}]}]}`,
	)
	if err != nil {
		t.Fatalf("多文件形态解析失败：%v", err)
	}
	if len(multi) != 2 || multi[0].Path != "a.go" || multi[1].Path != "b.go" {
		t.Fatalf("多文件形态结果不符合约定：%+v", multi)
	}
	if _, err := ParseProject(`{"edits":[{"old":"x","new":"y"}],"files":[{"path":"a","edits":[]}]}`); err == nil {
		t.Fatal("edits 与 files 同时出现必须被拒绝")
	}
	if _, err := ParseProject(`{"files":[{"edits":[]}]}`); err == nil {
		t.Fatal("files 条目缺少 path 必须被拒绝")
	}
}

/* TestApplyProjectTwoPhase 验证全部锚点核对通过才写盘，任一失败不产生任何变更 by:Leftyer dt:2024-08-06 */
func TestApplyProjectTwoPhase(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatalf("准备文件 %s 失败：%v", name, err)
		}
	}
	write("a.go", "port = 8090\n")
	write("b.go", "listen(8090)\n")
	entries, err := ParseProject(`{"files":[` +
		`{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},` +
		`{"path":"b.go","edits":[{"mode":"replace","old":"listen(8090)","new":"listen(8080)"}]}]}`)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	changed, err := ApplyProject(root, entries, 1<<20)
	if err != nil {
		t.Fatalf("应用失败：%v", err)
	}
	if len(changed) != 2 {
		t.Fatalf("应变更 2 个文件，实际 %v", changed)
	}
	for name, want := range map[string]string{"a.go": "port = 8080\n", "b.go": "listen(8080)\n"} {
		data, _ := os.ReadFile(filepath.Join(root, name))
		if string(data) != want {
			t.Fatalf("文件 %s 内容错误：got %q want %q", name, data, want)
		}
	}
	/* 第二个文件锚点错误时第一个文件不得被写入 */
	write("a.go", "port = 8090\n")
	broken, _ := ParseProject(`{"files":[` +
		`{"path":"a.go","edits":[{"mode":"replace","old":"8090","new":"8080"}]},` +
		`{"path":"b.go","edits":[{"mode":"replace","old":"不存在锚点","new":"x"}]}]}`)
	if _, err := ApplyProject(root, broken, 1<<20); err == nil {
		t.Fatal("锚点错误必须整体失败")
	}
	data, _ := os.ReadFile(filepath.Join(root, "a.go"))
	if string(data) != "port = 8090\n" {
		t.Fatalf("两阶段语义被破坏：失败时 a.go 仍被写入，实际 %q", data)
	}
	if err := ValidateProject(root, entries, 1<<20); err != nil {
		t.Fatalf("应用成功后试运行必须通过：%v", err)
	}
}

/* TestParseProjectRejectsDuplicate 同一文件在 files 里出现两次必须拒绝，否则后一份编辑会覆盖前一份 by:Leftyer dt:2024-08-06 */
func TestParseProjectRejectsDuplicate(t *testing.T) {
	raw := `{"files":[` +
		`{"path":"a.go","edits":[{"mode":"replace","old":"x","new":"y"}]},` +
		`{"path":"./A.GO","edits":[{"mode":"replace","old":"y","new":"z"}]}]}`
	if _, err := ParseProject(raw); err == nil {
		t.Fatal("重复目标文件必须被拒绝")
	}
}

/* TestApplyAppendNotFooledByInnerMatch 追加块在文件中间出现时仍要追加到末尾，不能当成已应用 by:Leftyer dt:2024-08-06 */
func TestApplyAppendNotFooledByInnerMatch(t *testing.T) {
	edits, err := Parse(`{"edits":[{"mode":"append","new":"return nil"}]}`)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	text, changed, err := Apply([]byte("func a() {\n\treturn nil\n}\n"), edits)
	if err != nil {
		t.Fatalf("追加失败：%v", err)
	}
	if changed != 1 {
		t.Fatalf("中间命中不应视为已追加，changed=%d", changed)
	}
	if want := "func a() {\n\treturn nil\n}\n\nreturn nil\n"; text != want {
		t.Fatalf("追加结果 %q 期望 %q", text, want)
	}
}

/* TestApplyAppendEmptyFile 空文件追加不得先顶出空行，非空文件保持前后各一空行分段 by:Leftyer dt:2024-08-06 */
func TestApplyAppendEmptyFile(t *testing.T) {
	edits, err := Parse(`{"edits":[{"mode":"append","new":"func Extra() {}"}]}`)
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	for content, want := range map[string]string{
		"":            "func Extra() {}\n",
		"\n":          "func Extra() {}\n",
		"package a\n": "package a\n\nfunc Extra() {}\n",
	} {
		text, changed, err := Apply([]byte(content), edits)
		if err != nil {
			t.Fatalf("追加失败：%v", err)
		}
		if changed != 1 || text != want {
			t.Fatalf("输入 %q 追加结果 %q（changed=%d），期望 %q", content, text, changed, want)
		}
	}
	/* 已存在同样内容时视为已应用，不重复追加 */
	if _, changed, err := Apply([]byte("func Extra() {}\n"), edits); err != nil || changed != 0 {
		t.Fatalf("重复追加应幂等，changed=%d err=%v", changed, err)
	}
}
