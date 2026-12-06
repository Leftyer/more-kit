/** kitexport.go 通用导出请求、结果与格式描述 by:Leftyer dt:2024-08-06 */

package kitexport

/** DefaultTitle 未指定标题时的导出文件名 by:Leftyer dt:2024-08-06 */
const DefaultTitle = `export`

/** DefaultSheet 未指定工作表时的默认工作表名 by:Leftyer dt:2024-08-06 */
const DefaultSheet = `Sheet1`

/** ExportColumn 导出列定义 by:Leftyer dt:2024-08-06 */
type ExportColumn struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Width int    `json:"width,omitempty"`
}

/** ExportRequest 统一导出请求 by:Leftyer dt:2024-08-06 */
type ExportRequest struct {
	Format  string           `json:"format"`
	Title   string           `json:"title"`
	Columns []ExportColumn   `json:"columns"`
	Rows    []map[string]any `json:"rows"`
	Sheet   string           `json:"sheet,omitempty"`
}

/** ExportResult 内存导出文件的正文与下载元数据 by:Leftyer dt:2024-08-06 */
type ExportResult struct {
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	Data     []byte `json:"data"`
}

/** ExportFormatInfo 单个可选导出格式的前端描述 by:Leftyer dt:2024-08-06 */
type ExportFormatInfo struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Ext   string `json:"ext"`
	Mime  string `json:"mime"`
}
