/* kitexport_sql.go SQL INSERT 导出与值转义 by:Leftyer dt:2026-11-09 */

package kitexport

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** buildSQL 按导出标题生成表名，并逐行生成带值转义的 INSERT 语句 */
func buildSQL(req ExportRequest) ([]byte, error) {
	var b strings.Builder
	table := "t_" + strings.ReplaceAll(strings.ToLower(kitfile.SafeFileName(req.Title)), "-", "_")
	_, _ = fmt.Fprintf(&b, "-- Export: %s\n-- Table: %s\n\n", req.Title, table)
	if len(req.Rows) == 0 {
		b.WriteString("-- (no data)\n")
		return []byte(b.String()), nil
	}
	cols := make([]string, len(req.Columns))
	for i, c := range req.Columns {
		cols[i] = c.Key
	}
	colSQL := strings.Join(cols, ", ")
	for _, row := range req.Rows {
		vals := make([]string, len(req.Columns))
		for i, c := range req.Columns {
			vals[i] = kitutility.SqlQuote(row[c.Key])
		}
		_, _ = fmt.Fprintf(&b, "INSERT INTO %s (%s) VALUES (%s);\n", table, colSQL, strings.Join(vals, ", "))
	}
	return []byte(b.String()), nil
}
