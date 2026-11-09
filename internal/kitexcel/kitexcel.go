/*
 * kitexcel.go Excel-difine
 * by:Leftyer
 * dt:2026-10-13
 */
package kitexcel

import (
	"fmt"

	excelize "github.com/xuri/excelize/v2"
)

/* Create a new workbook, add the target sheet and write headers at A1 by:Leftyer dt:2026-10-13 */
func NewFile(sheet string, header []any) *excelize.File {
	f := excelize.NewFile()
	_, _ = f.NewSheet(sheet)
	_ = f.SetSheetRow(sheet, "A1", &header)
	return f
}

/* Set width for a single column (1-based col index) by:Leftyer dt:2026-10-13 */
func SetColWidth(f *excelize.File, sheet string, col, width int) {
	if colName, err := excelize.ColumnNumberToName(col + 1); err == nil {
		_ = f.SetColWidth(sheet, colName, colName, float64(width))
	}
}

/* Write a data row starting at column A of the given 1-based row index by:Leftyer dt:2026-10-13 */
func SetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return f.SetSheetRow(sheet, fmt.Sprintf("A%d", row), &vals)
}

/* Serialize the workbook into []byte via buffer by:Leftyer dt:2026-10-13 */
func WriteBytes(f *excelize.File) ([]byte, error) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

/* High-level builder: generate xlsx bytes from headers / data rows / optional col widths by:Leftyer dt:2026-10-13 */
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
