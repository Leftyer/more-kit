/* morekit_TextEdit_test.go 结构化文本修改协议与真实文件校验 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestTextEditParse 验证代码块剥离、未闭合拒绝和占位符拦截 by:Leftyer dt:2024-08-06 */
func TestTextEditParse(t *testing.T) {
	raw := "```json\n{\"edits\":[{\"mode\":\"replace\",\"old\":\"old\",\"new\":\"new\"}]}\n```"
	edits, err := morekit.TextEditParse(raw)
	if err != nil || len(edits) != 1 || edits[0].Old != "old" || edits[0].New != fileNewDir {
		t.Fatalf("代码块修改单解析错误：edits=%+v err=%v", edits, err)
	}
	if _, err := morekit.TextEditParse("```json\n{\"edits\":[]}"); err == nil || !strings.Contains(
		err.Error(), "未闭合",
	) {
		t.Fatalf("未闭合代码块应被拒绝：%v", err)
	}
	placeholder := `{"edits":[{"mode":"append","old":"","new":"待提供"}]}`
	if _, err := morekit.TextEditParse(placeholder); err == nil || !morekit.TextEditContainsPlaceholder("待提供") {
		t.Fatalf("占位说明应被拒绝：%v", err)
	}
}

/* TestTextEditApply 验证唯一锚点冲突、精确替换与 append 幂等 by:Leftyer dt:2024-08-06 */
func TestTextEditApply(t *testing.T) {
	conflict := []morekit.TextEdit{{Mode: "replace", Old: "same", New: fileNewDir}}
	if _, _, err := morekit.TextEditApply([]byte("same same"), conflict); err == nil || !strings.Contains(err.Error(), "出现 2 次") {
		t.Fatalf("重复锚点应被拒绝：%v", err)
	}
	appendEdit := []morekit.TextEdit{{Mode: "append", New: "func Added() {}"}}
	updated, changed, err := morekit.TextEditApply([]byte("package sample\n"), appendEdit)
	if err != nil || changed != 1 || !strings.Contains(updated, "func Added() {}") {
		t.Fatalf("首次 append 失败：changed=%d err=%v", changed, err)
	}
	again, changed, err := morekit.TextEditApply([]byte(updated), appendEdit)
	if err != nil || changed != 0 || again != updated {
		t.Fatalf("重复 append 应幂等跳过：changed=%d err=%v", changed, err)
	}
}

/* TestTextEditValidateAtPath 验证纯新增任务禁止 replace，并允许合法 append by:Leftyer dt:2024-08-06 */
func TestTextEditValidateAtPath(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte("package sample\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	replace := `{"edits":[{"mode":"replace","old":"package sample","new":"package changed"}]}`
	if err := morekit.TextEditValidateAtPath(root, "main.go", "append", replace, 1024); err == nil {
		t.Fatal("append 操作不应允许 replace")
	}
	appendRaw := `{"edits":[{"mode":"append","old":"","new":"func Added() {}"}]}`
	if err := morekit.TextEditValidateAtPath(root, "main.go", "append", appendRaw, 1024); err != nil {
		t.Fatalf("合法 append 校验失败：%v", err)
	}
}
