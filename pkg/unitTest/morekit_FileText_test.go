/** morekit_FileText_test.go 文件名清洗与文本类型白名单用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
)

/** TestSafeFileNameClipsLongName 超长文件名按上限截主体、保留扩展名，避免落盘时整段被文件系统拒掉 by:Leftyer dt:2024-08-06 */
func TestSafeFileNameClipsLongName(t *testing.T) {
	long := strings.Repeat(`长`, 300) + `.txt`
	got := kitfile.SafeFileName(long)
	if runes := []rune(got); len(runes) > 100 {
		t.Fatalf(`文件名未截断，长度 %d`, len(runes))
	}
	if !strings.HasSuffix(got, `.txt`) {
		t.Fatalf(`扩展名被截坏: %s`, got[len(got)-8:])
	}
}

/** TestSafeFileNameStripsControlChars 控制字符会被 Win32 判非法名，必须整段清掉 by:Leftyer dt:2024-08-06 */
func TestSafeFileNameStripsControlChars(t *testing.T) {
	got := kitfile.SafeFileName("报\x00告\x01.txt")
	if strings.ContainsAny(got, "\x00\x01") {
		t.Fatalf(`控制字符未清理: %q`, got)
	}
	if got != `报告.txt` {
		t.Fatalf(`清洗结果异常: %q`, got)
	}
}

/** TestIsTextFileCoversDocsAndDotfiles 项目里的 README.md 与 .gitignore 都属于可编辑文本 by:Leftyer dt:2024-08-06 */
func TestIsTextFileCoversDocsAndDotfiles(t *testing.T) {
	for _, name := range []string{`README.md`, `notes.txt`, `build.ps1`, `.gitignore`, `.npmrc`, `go.mod`} {
		if !kitfile.IsTextFile(name) {
			t.Fatalf(`%s 应被识别为文本文件`, name)
		}
	}
	if kitfile.IsTextFile(`app.exe`) {
		t.Fatal(`app.exe 不应被识别为文本文件`)
	}
}
