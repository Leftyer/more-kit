/** kitexport_json.go 保留标题、列定义和原始行的 JSON 导出 by:Leftyer dt:2024-08-06 */

package kitexport

import "encoding/json"

/** buildJSON 将完整导出请求中的交付字段序列化为 JSON by:Leftyer dt:2024-08-06 */
func buildJSON(req ExportRequest) ([]byte, error) {
	return json.Marshal(map[string]any{`title`: req.Title, `columns`: req.Columns, `rows`: req.Rows})
}
