/* kitexcel.go Excel 导出辅助 by:Leftyer dt:2026-10-13 */

package kitexcel

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

/* NewFile 新建工作簿，写入目标工作表并在 A1 起写表头 by:Leftyer dt:2026-10-13 */
func NewFile(sheet string, header []any) *excelize.File {
	f := excelize.NewFile()
	_, _ = f.NewSheet(sheet)
	_ = f.SetSheetRow(sheet, "A1", &header)
	return f
}

/* SetColWidth 设置单列列宽，列号从 1 开始 by:Leftyer dt:2026-10-13 */
func SetColWidth(f *excelize.File, sheet string, col, width int) {
	if colName, err := excelize.ColumnNumberToName(col + 1); err == nil {
		_ = f.SetColWidth(sheet, colName, colName, float64(width))
	}
}

/* SetRow 从 A 列写入一行数据，行号从 1 开始 by:Leftyer dt:2026-10-13 */
func SetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return f.SetSheetRow(sheet, fmt.Sprintf("A%d", row), &vals)
}

/* WriteBytes 经缓冲区把工作簿序列化成字节 by:Leftyer dt:2026-10-13 */
func WriteBytes(f *excelize.File) ([]byte, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

/* Build 一步出 xlsx 字节：表头 + 数据行 + 可选列宽 by:Leftyer dt:2026-10-13 */
func Build(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	if sheet == "" {
		sheet = "Sheet1"
	}
	f := NewFile(sheet, header)
	for i, w := range widths {
		if w > 0 {
			SetColWidth(f, sheet, i, w)
		}
	}
	for rIdx, row := range rows {
		if err := SetRow(f, sheet, rIdx+2, row); err != nil {
			return nil, err
		}
	}
	return WriteBytes(f)
}
