/** morekit_excel.go Excel 构建门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitexcel"
)

/**---------------  Excel 导出 ---------------*/


/** Excel-Build by:Leftyer dt:2024-08-06 */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitexcel.Build(sheet, header, rows, widths)
}
