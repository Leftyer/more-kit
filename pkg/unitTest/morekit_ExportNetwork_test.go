/* morekit_ExportNetwork_test.go Excel 导出与端口探测用例 by:Leftyer dt:2026-12-03 */

package unitTest

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
	excelize "github.com/xuri/excelize/v2"
)

/* TestExcelBuildSingleSheet 指定表名导出时不得残留默认空表 Sheet1，列宽按 1 基生效 by:Leftyer dt:2026-12-03 */
func TestExcelBuildSingleSheet(t *testing.T) {
	data, err := morekit.ExcelBuild("明细", []any{"名称", "数量"}, [][]any{{"a", 2}}, []int{20, 10})
	if err != nil {
		t.Fatalf("导出失败: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("打开导出文件失败: %v", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) != 1 || sheets[0] != "明细" {
		t.Fatalf("导出文件应只有「明细」一张表，实际: %v", sheets)
	}
	if width, err := f.GetColWidth("明细", "A"); err != nil || width != 20 {
		t.Fatalf("A 列宽应为 20，实际: width=%v err=%v", width, err)
	}
	if width, err := f.GetColWidth("明细", "B"); err != nil || width != 10 {
		t.Fatalf("B 列宽应为 10，实际: width=%v err=%v", width, err)
	}
	if cell, err := f.GetCellValue("明细", "A2"); err != nil || cell != "a" {
		t.Fatalf("A2 应为 a，实际: %q err=%v", cell, err)
	}
}

/* TestExportAndSaveAtomic 另存为走原子写：目标目录里不能残留临时文件，内容与内存导出一致 by:Leftyer dt:2026-12-04 */
func TestExportAndSaveAtomic(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "报表.csv")
	req := morekit.ExportRequest{
		Title: "报表", Format: "csv",
		Columns: []morekit.ExportColumn{{Key: "name", Title: "名称"}},
		Rows:    []map[string]any{{"name": "甲"}},
	}
	res := morekit.ExportAndSave(req, dest)
	if res.Code != 1 {
		t.Fatalf("另存失败: %s", res.Message)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("读回失败: %v", err)
	}
	if !bytes.Contains(data, []byte("甲")) {
		t.Fatalf("文件内容不含数据: %q", string(data))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("列目录失败: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "报表.csv" {
		t.Fatalf("目录里应只有目标文件，实际: %v", entries)
	}
}

/* TestNetworkPortGuards 非法端口按占用处理，可用端口必须落在预设段内 by:Leftyer dt:2026-12-03 */
func TestNetworkPortGuards(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		if !morekit.NetworkIsPortActivate(port) {
			t.Fatalf("非法端口 %d 应返回不可用", port)
		}
	}
	got := morekit.NetworkGetFreePort()
	if got < 2000 || got > 60000 {
		t.Fatalf("可用端口应落在 2000-60000，实际: %d", got)
	}
}
