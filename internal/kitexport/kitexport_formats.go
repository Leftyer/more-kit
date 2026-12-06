/** kitexport_formats.go 前端可选导出格式清单 by:Leftyer dt:2024-08-06 */

package kitexport

import "gitee.com/Leftyer/more-kit/internal/kitutility"

/** 导出格式名与文件扩展名同值 by:Leftyer dt:2024-08-06 */
const (
	exportXLSX = `xlsx`
	exportCSV  = `csv`
	exportJSON = `json`
	exportSQL  = `sql`
)

/** ExportFormats 返回 Excel、CSV、JSON、SQL 的扩展名和 MIME 描述 by:Leftyer dt:2024-08-06 */
func ExportFormats() kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: `查询成功`, Data: []ExportFormatInfo{
		{Value: `excel`, Label: `Excel（.xlsx）`, Ext: exportXLSX, Mime: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`},
		{Value: exportCSV, Label: `CSV（.csv）`, Ext: exportCSV, Mime: `text/csv; charset=utf-8`},
		{Value: exportJSON, Label: `JSON（.json）`, Ext: exportJSON, Mime: `application/json; charset=utf-8`},
		{Value: exportSQL, Label: `SQL（.sql）`, Ext: exportSQL, Mime: `application/sql; charset=utf-8`},
	}}
}
