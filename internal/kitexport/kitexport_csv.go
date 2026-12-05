/* kitexport_csv.go 带 UTF-8 BOM 的 CSV 导出构建 by:Leftyer dt:2024-08-06 */

package kitexport

import (
	"encoding/csv"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* buildCSV 按列定义生成带 BOM 的 CSV，并保留标准引号转义 by:Leftyer dt:2024-08-06 */
func buildCSV(req ExportRequest) ([]byte, error) {
	var buf strings.Builder
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	hdr := make([]string, len(req.Columns))
	for i, c := range req.Columns {
		hdr[i] = c.Title
	}
	if err := w.Write(hdr); err != nil {
		return nil, err
	}
	for _, row := range req.Rows {
		rec := make([]string, len(req.Columns))
		for i, c := range req.Columns {
			rec[i] = kitutility.ToString(row[c.Key])
		}
		if err := w.Write(rec); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}
