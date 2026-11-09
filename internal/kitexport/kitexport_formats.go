/* kitexport_formats.go 前端可选导出格式清单 by:Leftyer dt:2026-11-09 */

package kitexport

import "gitee.com/Leftyer/more-kit/internal/kitutility"

/** ExportFormats 返回 Excel、CSV、JSON、SQL 的扩展名和 MIME 描述 */
func ExportFormats() kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: "查询成功", Data: []ExportFormatInfo{
		{Value: "excel", Label: "Excel（.xlsx）", Ext: "xlsx", Mime: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{Value: "csv", Label: "CSV（.csv）", Ext: "csv", Mime: "text/csv; charset=utf-8"},
		{Value: "json", Label: "JSON（.json）", Ext: "json", Mime: "application/json; charset=utf-8"},
		{Value: "sql", Label: "SQL（.sql）", Ext: "sql", Mime: "application/sql; charset=utf-8"},
	}}
}
