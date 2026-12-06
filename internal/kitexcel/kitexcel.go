/** kitexcel.go Excel 导出辅助 by:Leftyer dt:2024-08-06 */

package kitexcel

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

/** NewFile 新建工作簿，写入目标工作表并在 A1 起写表头 by:Leftyer dt:2024-08-06 */
func NewFile(sheet string, header []any) *excelize.File {
	f := excelize.NewFile()
	if sheet == `` || sheet == `Sheet1` {
		_ = f.SetSheetRow(`Sheet1`, `A1`, &header)
		return f
	}
	idx, err := f.NewSheet(sheet)
	if err != nil {
		_ = f.SetSheetRow(`Sheet1`, `A1`, &header)
		return f
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet(`Sheet1`)
	_ = f.SetSheetRow(sheet, `A1`, &header)
	return f
}

/** SetColWidth 设置单列列宽 by:Leftyer dt:2024-08-06 */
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

/** SetRow 从 A 列写入一行数据 by:Leftyer dt:2024-08-06 */
func SetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return f.SetSheetRow(sheet, fmt.Sprintf(`A%d`, row), &vals)
}

/** WriteBytes 经缓冲区把工作簿序列化成字节 by:Leftyer dt:2024-08-06 */
func WriteBytes(f *excelize.File) ([]byte, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

/** Build 一步出 xlsx 字节 by:Leftyer dt:2024-08-06 */
func Build(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	if sheet == `` {
		sheet = `Sheet1`
	}
	f := NewFile(sheet, header)
	defer func() { _ = f.Close() }()
	for i, w := range widths {
		SetColWidth(f, sheet, i+1, w)
	}
	cols := len(header)
	for rIdx, row := range rows {
		if err := SetRow(f, sheet, rIdx+2, row); err != nil {
			return nil, err
		}
		if len(row) > cols {
			cols = len(row)
		}
	}
	setDimension(f, sheet, cols, len(rows)+1)
	return WriteBytes(f)
}

/** setDimension 按实际行列回写工作表 dimension，缺失会让 read_only 模式只读到首行 by:Leftyer dt:2026-12-06 */
func setDimension(f *excelize.File, sheet string, cols, lastRow int) {
	if cols < 1 || lastRow < 1 {
		return
	}
	if col, err := excelize.ColumnNumberToName(cols); err == nil {
		_ = f.SetSheetDimension(sheet, fmt.Sprintf(`A1:%s%d`, col, lastRow))
	}
}
