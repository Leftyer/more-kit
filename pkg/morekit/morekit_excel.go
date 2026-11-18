/* morekit_excel.go Excel 构建门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitexcel"
	excelize "github.com/xuri/excelize/v2"
)

/*---------------  Excel Area ---------------*/

/* Excel-NewFile by:Leftyer dt:2026-10-13 */
func ExcelNewFile(sheet string, header []any) *excelize.File {
	return kitexcel.NewFile(sheet, header)
}

/* Excel-SetColWidth by:Leftyer dt:2026-10-13 */
func ExcelSetColWidth(f *excelize.File, sheet string, col, width int) {
	kitexcel.SetColWidth(f, sheet, col, width)
}

/* Excel-SetRow by:Leftyer dt:2026-10-13 */
func ExcelSetRow(f *excelize.File, sheet string, row int, vals []any) error {
	return kitexcel.SetRow(f, sheet, row, vals)
}

/* Excel-WriteBytes by:Leftyer dt:2026-10-13 */
func ExcelWriteBytes(f *excelize.File) ([]byte, error) {
	return kitexcel.WriteBytes(f)
}

/* Excel-Build by:Leftyer dt:2026-10-13 */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitexcel.Build(sheet, header, rows, widths)
}
