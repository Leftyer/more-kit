/*
 * kitExcel.go Excel-difine
 * by:Leftyer
 * dt:2026-10-13
 */
package kitExcel

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

/* Excel-NewFile 创建 Excel 并写入表头 by:Leftyer dt:2026-10-13 */
func NewFile(sheet string, header []any) *excelize.File {
	f := excelize.NewFile()
	f.NewSheet(sheet)
	f.SetSheetRow(sheet, "A1", &header)
	return f
}

/* Excel-SetColWidth 设置指定列宽 by:Leftyer dt:2026-10-13 */
func SetColWidth(f *excelize.File, sheet string, col, width int) {
	if colName, err := excelize.ColumnNumberToName(col + 1); err == nil {
		_ = f.SetColWidth(sheet, colName, colName, float64(width))
	}
}

/* Excel-SetRow 写入数据行 by:Leftyer dt:2026-10-13 */
func SetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return f.SetSheetRow(sheet, fmt.Sprintf("A%d", row), &vals)
}

/* Excel-WriteBytes 将工作簿序列化为字节 by:Leftyer dt:2026-10-13 */
func WriteBytes(f *excelize.File) ([]byte, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

/* Excel-Build 根据表头/数据行/列宽生成 xlsx 字节 by:Leftyer dt:2026-10-13 */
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
