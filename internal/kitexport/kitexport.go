/* kitexport.go 通用导出请求、结果与格式描述 by:Leftyer dt:2026-11-09 */

package kitexport

/** DefaultTitle 未指定标题时的导出文件名 */
const DefaultTitle = "export"

/** DefaultSheet 未指定工作表时的默认工作表名 */
const DefaultSheet = "Sheet1"

/** ExportColumn 导出列定义；Key 对应 Rows 中 map 的键 */
type ExportColumn struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Width int    `json:"width,omitempty"`
}

/** ExportRequest 统一导出请求 */
type ExportRequest struct {
	/** excel / csv / json / sql */
	Format  string           `json:"format"`
	Title   string           `json:"title"`
	Columns []ExportColumn   `json:"columns"`
	Rows    []map[string]any `json:"rows"`
	Sheet   string           `json:"sheet,omitempty"`
}

/** ExportResult 内存导出文件的正文与下载元数据 */
type ExportResult struct {
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	Data     []byte `json:"data"`
}

/** ExportFormatInfo 单个可选导出格式的前端描述 */
type ExportFormatInfo struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Ext   string `json:"ext"`
	Mime  string `json:"mime"`
}
