/** morekit_Template_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestUnit-TplLoad by:Leftyer dt:2024-08-06 */
func TestTplLoad(t *testing.T) {
	fmt.Println(`========== TestTplLoad Begin ==========`)
	tplFile := filepath.Join(tmp, `test.tpl`)
	outFile := filepath.Join(tmp, `out.txt`)

	tplContent := `Hello {{.Name}}!`
	if err := os.WriteFile(tplFile, []byte(tplContent), 0o644); err != nil {
		t.Fatalf(`write tpl: %v`, err)
	}

	cfg := morekit.TmplConfig{TplPath: tplFile, GenPath: outFile, Meta: map[string]any{`Name`: `World`}}

	if err := morekit.TplLoad(cfg); err != nil {
		t.Fatalf(`TplLoad: %v`, err)
	}

	got, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf(`read out: %v`, err)
	}
	want := `Hello World!`
	if string(got) != want {
		t.Fatalf(`want %q, got %q`, want, string(got))
	}

	fmt.Println(`========== TestTplLoad End ==========`)
}

/** TestBenchmark-TplLoad by:Leftyer dt:2024-08-06 */
func BenchmarkTplLoad(b *testing.B) {
	fmt.Println(`========== BenchmarkTplLoad Begin ==========`)

	tmpDir := b.TempDir()
	tplFile := filepath.Join(tmpDir, `bench.tpl`)
	outFile := filepath.Join(tmpDir, `bench.out`)

	tplContent := `Benchmark {{.ID}}`
	if err := os.WriteFile(tplFile, []byte(tplContent), 0o644); err != nil {
		b.Fatalf(`write tpl: %v`, err)
	}

	cfg := morekit.TmplConfig{TplPath: tplFile, GenPath: outFile, Meta: map[string]any{`ID`: 1}}

	b.ResetTimer()
	for b.Loop() {
		_ = morekit.TplLoad(cfg)
	}
	fmt.Println(`========== BenchmarkTplLoad End ==========`)
}

/** TestTextEditParse 验证代码块剥离、未闭合拒绝和占位符拦截 by:Leftyer dt:2024-08-06 */
func TestTextEditParse(t *testing.T) {
	raw := "```json\n{\"edits\":[{\"mode\":\"replace\",\"old\":\"old\",\"new\":\"new\"}]}\n```"
	edits, err := morekit.TextEditParse(raw)
	if err != nil || len(edits) != 1 || edits[0].Old != `old` || edits[0].New != fileNewDir {
		t.Fatalf(`代码块修改单解析错误：edits=%+v err=%v`, edits, err)
	}
	if _, err := morekit.TextEditParse("```json\n{\"edits\":[]}"); err == nil || !strings.Contains(err.Error(), `未闭合`) {
		t.Fatalf(`未闭合代码块应被拒绝：%v`, err)
	}
	placeholder := `{"edits":[{"mode":"append","old":"","new":"待提供"}]}`
	if _, err := morekit.TextEditParse(placeholder); err == nil || !morekit.TextEditContainsPlaceholder(`待提供`) {
		t.Fatalf(`占位说明应被拒绝：%v`, err)
	}
}

/** TestTextEditApply 验证唯一锚点冲突、精确替换与 append 幂等 by:Leftyer dt:2024-08-06 */
func TestTextEditApply(t *testing.T) {
	conflict := []morekit.TextEdit{{Mode: `replace`, Old: `same`, New: fileNewDir}}
	if _, _, err := morekit.TextEditApply([]byte(`same same`), conflict); err == nil || !strings.Contains(err.Error(), `出现 2 次`) {
		t.Fatalf(`重复锚点应被拒绝：%v`, err)
	}
	appendEdit := []morekit.TextEdit{{Mode: `append`, New: `func Added() {}`}}
	updated, changed, err := morekit.TextEditApply([]byte("package sample\n"), appendEdit)
	if err != nil || changed != 1 || !strings.Contains(updated, `func Added() {}`) {
		t.Fatalf(`首次 append 失败：changed=%d err=%v`, changed, err)
	}
	again, changed, err := morekit.TextEditApply([]byte(updated), appendEdit)
	if err != nil || changed != 0 || again != updated {
		t.Fatalf(`重复 append 应幂等跳过：changed=%d err=%v`, changed, err)
	}
}

/** TestTextEditValidateAtPath 验证纯新增任务禁止 replace，并允许合法 append by:Leftyer dt:2024-08-06 */
func TestTextEditValidateAtPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, `main.go`), []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	replace := `{"edits":[{"mode":"replace","old":"package sample","new":"package changed"}]}`
	if err := morekit.TextEditValidateAtPath(root, `main.go`, `append`, replace, 1024); err == nil {
		t.Fatal(`append 操作不应允许 replace`)
	}
	appendRaw := `{"edits":[{"mode":"append","old":"","new":"func Added() {}"}]}`
	if err := morekit.TextEditValidateAtPath(root, `main.go`, `append`, appendRaw, 1024); err != nil {
		t.Fatalf(`合法 append 校验失败：%v`, err)
	}
}

/** 版本号用例的统一期望值 by:Leftyer dt:2024-08-06 */
const utilityTestVersion = `1.0.0`

/** TestUnit-AppDataPath by:Leftyer dt:2024-08-06 */
func TestAppDataPath(t *testing.T) {
	fmt.Println(`========== TestAppDataPath Begin ==========`)
	app := `Test`
	path, err := morekit.AppDataPath(app)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(`AppName:=>`, app)
	fmt.Println(`AppDataPath:=>`, path)
	fmt.Println(`========== TestAppDataPath End ==========`)
}

/** TestBenchmark-AppDataPath by:Leftyer dt:2024-08-06 */
func BenchmarkAppDataPath(b *testing.B) {
	fmt.Println(`========== BenchmarkAppDataPath Begin ==========`)
	app := `benchApp`
	for b.Loop() {
		_, _ = morekit.AppDataPath(app)
	}
	fmt.Println(`========== BenchmarkAppDataPath End ==========`)
}

/** TestCompareVersion 版本比较 by:Leftyer dt:2024-08-06 */
func TestCompareVersion(t *testing.T) {
	fmt.Println(`========== TestCompareVersion Begin ==========`)
	cases := []struct {
		cur, latest string
		want        int
	}{
		{utilityTestVersion, utilityTestVersion, 0},
		{utilityTestVersion, `1.0.1`, -1},
		{`1.1.0`, `1.0.9`, 1},
		{`1.2`, `1.2.3`, -1},
	}
	for _, c := range cases {
		if got := morekit.VersionCompare(c.cur, c.latest); got != c.want {
			t.Fatalf(`CompareVersion(%q,%q)=%d want %d`, c.cur, c.latest, got, c.want)
		}
	}
	fmt.Println(`========== TestCompareVersion End ==========`)
}
