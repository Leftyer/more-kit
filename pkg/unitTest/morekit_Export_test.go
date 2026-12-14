/** morekit_Export_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
	excelize "github.com/xuri/excelize/v2"
)

/** exportTestRequest 构造包含逗号和单引号的固定导出样本 by:Leftyer dt:2024-08-06 */
func exportTestRequest(format string) morekit.ExportRequest {
	return morekit.ExportRequest{Format: format, Title: `report/客户`, Sheet: `Data`, Columns: []morekit.ExportColumn{{Key: `name`, Title: `姓名`, Width: 18}, {Key: `note`, Title: `备注`, Width: 30}}, Rows: []map[string]any{{`name`: `Alice`, `note`: `O'Reilly,Inc`}}}
}

/** TestExportFourFormats 验证四种格式均生成正确文件签名、正文和安全文件名 by:Leftyer dt:2024-08-06 */
func TestExportFourFormats(t *testing.T) {
	formats := morekit.ExportFormats()
	list, ok := formats.Data.([]morekit.ExportFormatInfo)
	if formats.Code != 1 || !ok || len(list) != 4 {
		t.Fatalf(`导出格式清单错误：%+v`, formats)
	}
	for _, format := range []string{`excel`, `csv`, `json`, `sql`} {
		t.Run(format, func(t *testing.T) {
			res := morekit.Export(exportTestRequest(format))
			result, ok := res.Data.(morekit.ExportResult)
			if res.Code != 1 || !ok || len(result.Data) == 0 {
				t.Fatalf(`生成 %s 失败：%+v`, format, res)
			}
			if !strings.HasPrefix(result.FileName, `report_客户.`) {
				t.Fatalf(`文件名未安全化：%s`, result.FileName)
			}
			switch format {
			case `excel`:
				if !bytes.HasPrefix(result.Data, []byte(`PK`)) {
					t.Fatal(`Excel 文件缺少 ZIP 签名`)
				}
			case `csv`:
				if !bytes.HasPrefix(result.Data, []byte("\xEF\xBB\xBF")) || !strings.Contains(string(result.Data), `O'Reilly,Inc`) {
					t.Fatal(`CSV 缺少 BOM 或字段内容`)
				}
			case `json`:
				if !json.Valid(result.Data) {
					t.Fatal(`JSON 导出不是有效 JSON`)
				}
			case `sql`:
				if !strings.Contains(string(result.Data), `'O''Reilly,Inc'`) {
					t.Fatalf(`SQL 单引号未转义：%s`, result.Data)
				}
			}
		})
	}
}

/** TestExportEmptyRowsAndSave 验证空 rows、内存导出和另存为两条交付路径 by:Leftyer dt:2024-08-06 */
func TestExportEmptyRowsAndSave(t *testing.T) {
	req := exportTestRequest(`sql`)
	req.Rows = nil
	res := morekit.ExportAndSave(req, ``)
	result, ok := res.Data.(morekit.ExportResult)
	if res.Code != 1 || !ok || !strings.Contains(string(result.Data), `-- (no data)`) {
		t.Fatalf(`空行内存导出失败：%+v`, res)
	}
	path := filepath.Join(t.TempDir(), `empty.sql`)
	saved := morekit.ExportAndSave(req, path)
	if saved.Code != 1 || saved.Message != `保存成功` {
		t.Fatalf(`另存为失败：%+v`, saved)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, result.Data) {
		t.Fatalf(`另存为字节与内存导出不同：err=%v`, err)
	}
}

/** TestExcelBuildSingleSheet 指定表名导出时不得残留默认空表 Sheet1，列宽按 1 基生效 by:Leftyer dt:2024-08-06 */
func TestExcelBuildSingleSheet(t *testing.T) {
	data, err := morekit.ExcelBuild(`明细`, []any{`名称`, `数量`}, [][]any{{`a`, 2}}, []int{20, 10})
	if err != nil {
		t.Fatalf(`导出失败: %v`, err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf(`打开导出文件失败: %v`, err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) != 1 || sheets[0] != `明细` {
		t.Fatalf(`导出文件应只有「明细」一张表，实际: %v`, sheets)
	}
	if width, err := f.GetColWidth(`明细`, `A`); err != nil || width != 20 {
		t.Fatalf(`A 列宽应为 20，实际: width=%v err=%v`, width, err)
	}
	if width, err := f.GetColWidth(`明细`, `B`); err != nil || width != 10 {
		t.Fatalf(`B 列宽应为 10，实际: width=%v err=%v`, width, err)
	}
	if cell, err := f.GetCellValue(`明细`, `A2`); err != nil || cell != `a` {
		t.Fatalf(`A2 应为 a，实际: %q err=%v`, cell, err)
	}
}

/** TestExportAndSaveAtomic 另存为走原子写：目标目录里不能残留临时文件，内容与内存导出一致 by:Leftyer dt:2024-08-06 */
func TestExportAndSaveAtomic(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, `报表.csv`)
	req := morekit.ExportRequest{Title: `报表`, Format: `csv`, Columns: []morekit.ExportColumn{{Key: `name`, Title: `名称`}}, Rows: []map[string]any{{`name`: `甲`}}}
	res := morekit.ExportAndSave(req, dest)
	if res.Code != 1 {
		t.Fatalf(`另存失败: %s`, res.Message)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf(`读回失败: %v`, err)
	}
	if !bytes.Contains(data, []byte(`甲`)) {
		t.Fatalf(`文件内容不含数据: %q`, string(data))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf(`列目录失败: %v`, err)
	}
	if len(entries) != 1 || entries[0].Name() != `报表.csv` {
		t.Fatalf(`目录里应只有目标文件，实际: %v`, entries)
	}
}

/** TestNetworkPortGuards 非法端口按占用处理，可用端口必须落在预设段内 by:Leftyer dt:2024-08-06 */
func TestNetworkPortGuards(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		if !morekit.NetworkIsPortActivate(port) {
			t.Fatalf(`非法端口 %d 应返回不可用`, port)
		}
	}
	got := morekit.NetworkGetFreePort()
	if got < 2000 || got > 60000 {
		t.Fatalf(`可用端口应落在 2000-60000，实际: %d`, got)
	}
}

/** TestUnit-NetworkIsPortActivate by:Leftyer dt:2024-08-06 */
func TestNetworkIsPortActivate(t *testing.T) {
	fmt.Println(`========== TestNetworkIsPortActivate Begin ==========`)
	port := 80
	if !morekit.NetworkIsPortActivate(port) {
		fmt.Println(`Port`, strconv.Itoa(int(port)), `is not in use.`)
	} else {
		fmt.Println(`Port`, strconv.Itoa(int(port)), `is already in use.`)
	}
	fmt.Println(`========== TestNetworkIsPortActivate End ==========`)
}

/** TestUnit-NetworkGetFreePort by:Leftyer dt:2024-08-06 */
func TestNetworkGetFreePort(t *testing.T) {
	fmt.Println(`========== TestNetworkGetFreePort Begin ==========`)
	p := morekit.NetworkGetFreePort()
	if p == 0 {
		t.Fatal(`GetFreePort returned 0`)
	}
	fmt.Println(`The current idle port:`, p)
	fmt.Println(`========== TestNetworkGetFreePort End ==========`)
}

/** BenchmarkNetworkGetFreePort by:Leftyer dt:2024-08-06 */
func BenchmarkNetworkGetFreePort(b *testing.B) {
	fmt.Println(`========== BenchmarkNetworkGetFreePort Begin ==========`)
	for b.Loop() {
		_ = morekit.NetworkGetFreePort()
	}
	fmt.Println(`========== BenchmarkNetworkGetFreePort End ==========`)
}
