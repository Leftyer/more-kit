/* kitexcel.go Excel 导出辅助 by:Leftyer dt:2026-10-13 */

package kitexcel

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

/* NewFile 新建工作簿，写入目标工作表并在 A1 起写表头；默认空表 Sheet1 一并删除 by:Leftyer dt:2026-12-03 */
func NewFile(sheet string, header []any) *excelize.File {
	f := excelize.NewFile()
	if sheet == "" || sheet == "Sheet1" {
		_ = f.SetSheetRow("Sheet1", "A1", &header)
		return f
	}
	idx, err := f.NewSheet(sheet)
	if err != nil {
		_ = f.SetSheetRow("Sheet1", "A1", &header)
		return f
	}
	f.SetActiveSheet(idx)
	/* 留着默认 Sheet1 会让导出文件多出一张空表，打开时先看到空白页 */
	_ = f.DeleteSheet("Sheet1")
	_ = f.SetSheetRow(sheet, "A1", &header)
	return f
}

/* SetColWidth 设置单列列宽，列号从 1 开始（A 列传 1） by:Leftyer dt:2026-12-03 */
func SetColWidth(f *excelize.File, sheet string, col, width int) {
	if col <= 0 || width <= 0 {
		return
	}
	colName, err := excelize.ColumnNumberToName(col)
	if err != nil {
		return
	}
	_ = f.SetColWidth(sheet, colName, colName, float64(width))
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

/* Build 一步出 xlsx 字节：表头 + 数据行 + 可选列宽（widths 第 i 项对应第 i+1 列） by:Leftyer dt:2026-12-03 */
func Build(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	if sheet == "" {
		sheet = "Sheet1"
	}
	f := NewFile(sheet, header)
	defer func() { _ = f.Close() }()
	for i, w := range widths {
		SetColWidth(f, sheet, i+1, w)
	}
	for rIdx, row := range rows {
		if err := SetRow(f, sheet, rIdx+2, row); err != nil {
			return nil, err
		}
	}
	return WriteBytes(f)
}
