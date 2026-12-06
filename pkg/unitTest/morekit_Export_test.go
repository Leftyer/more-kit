/** morekit_Export_test.go 四种导出格式、空行、转义与另存为验证 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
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
