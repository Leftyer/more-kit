/* morekit_FileSafety_test.go 文件名清理与上传路径用例 by:Leftyer dt:2026-12-03 */

package unitTest

import (
	"bytes"
	"mime/multipart"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestSafeFileNameReserved  Windows 设备名与纯点名一律回退 export，正常名保持原样 by:Leftyer dt:2026-12-03 */
func TestSafeFileNameReserved(t *testing.T) {
	cases := map[string]string{
		"CON":          "export",
		"con.txt":      "export",
		"COM1":         "export",
		"LPT9.csv":     "export",
		"..":           "export",
		"  .  ":        "export",
		"":             "export",
		"报表":           "报表",
		"a:b*c?.xlsx":  "a_b_c_.xlsx",
		"console.xlsx": "console.xlsx",
	}
	for in, want := range cases {
		if got := morekit.FileSafeName(in); got != want {
			t.Fatalf("FileSafeName(%q)=%q want %q", in, got, want)
		}
	}
}

/* TestUploadFileRejectsEscape 子目录越界必须在上传前被拒 by:Leftyer dt:2026-12-03 */
func TestUploadFileRejectsEscape(t *testing.T) {
	cfg := morekit.FileConfig{UploadRoot: t.TempDir()}
	for _, sub := range []string{"../escape", "a/../../b"} {
		header := newUploadHeader(t, "x.txt", []byte("data"))
		if _, err := morekit.FileUploadWithConfig(cfg, sub, header); err == nil {
			t.Fatalf("子目录 %q 应被拒绝", sub)
		}
	}
	header := newUploadHeader(t, "ok.txt", []byte("data"))
	res, err := morekit.FileUploadWithConfig(cfg, "docs", header)
	if err != nil {
		t.Fatalf("合法子目录上传失败: %v", err)
	}
	if res.SavePath != "docs/"+res.SavedName && res.SavePath != `docs\`+res.SavedName {
		t.Fatalf("SavePath 应与磁盘位置一致: %q", res.SavePath)
	}
}

/* newUploadHeader 用内存 multipart 造一个 *multipart.FileHeader by:Leftyer dt:2026-12-03 */
func newUploadHeader(t *testing.T, name string, data []byte) *multipart.FileHeader {
	t.Helper()
	body := new(bytes.Buffer)
	w := multipart.NewWriter(body)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("构造表单失败: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("写表单失败: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("关闭表单失败: %v", err)
	}
	req := multipart.NewReader(body, w.Boundary())
	form, err := req.ReadForm(int64(len(data)) + 1024)
	if err != nil {
		t.Fatalf("解析表单失败: %v", err)
	}
	return form.File["file"][0]
}
