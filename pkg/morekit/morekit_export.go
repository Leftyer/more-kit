/** morekit_export.go 多格式导出门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitexport"
)

/**---------------  数据导出 ---------------*/

type (
	/** ExportColumn 导出列与数据键映射 */
	ExportColumn = kitexport.ExportColumn
	/** ExportRequest 统一导出请求 */
	ExportRequest = kitexport.ExportRequest
	/** ExportResult 内存文件及其下载元数据 */
	ExportResult = kitexport.ExportResult
	/** ExportFormatInfo 可选导出格式描述 */
	ExportFormatInfo = kitexport.ExportFormatInfo
)

/** ExportFormats 返回前端可选的四种导出格式 by:Leftyer dt:2024-08-06 */
func ExportFormats() APIResult {
	return kitexport.ExportFormats()
}

/** Export 按请求格式生成内存文件 by:Leftyer dt:2024-08-06 */
func Export(req ExportRequest) APIResult {
	return kitexport.Export(req)
}

/** ExportAndSave 返回内存文件，或在 destPath 非空时写入磁盘 by:Leftyer dt:2024-08-06 */
func ExportAndSave(req ExportRequest, destPath string) APIResult {
	return kitexport.ExportAndSave(req, destPath)
}
