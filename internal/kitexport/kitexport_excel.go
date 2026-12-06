/** kitexport_excel.go Excel 导出构建 by:Leftyer dt:2024-08-06 */

package kitexport

import "gitee.com/Leftyer/more-kit/internal/kitexcel"

/** buildExcel 按列顺序生成 Excel 表头、数据行和列宽 by:Leftyer dt:2024-08-06 */
func buildExcel(req ExportRequest) ([]byte, error) {
	header, widths := make([]any, len(req.Columns)), make([]int, len(req.Columns))
	for i, c := range req.Columns {
		header[i], widths[i] = c.Title, c.Width
	}
	rows := make([][]any, len(req.Rows))
	for rIdx, row := range req.Rows {
		vals := make([]any, len(req.Columns))
		for cIdx, c := range req.Columns {
			vals[cIdx] = row[c.Key]
		}
		rows[rIdx] = vals
	}
	return kitexcel.Build(req.Sheet, header, rows, widths)
}
