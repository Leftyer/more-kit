/** kitexport_sql.go SQL INSERT 导出与值转义 by:Leftyer dt:2024-08-06 */

package kitexport

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** 列名必须是合法 SQL 标识符 by:Leftyer dt:2024-08-06 */
var sqlIdentifierPattern = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_]*$`)

/** buildSQL 按导出标题生成表名，并逐行生成带值转义的 INSERT 语句 by:Leftyer dt:2024-08-06 */
func buildSQL(req ExportRequest) ([]byte, error) {
	var b strings.Builder
	table := `t_` + strings.ToLower(sqlIdentifier(req.Title, `export`))
	_, _ = fmt.Fprintln(&b, `-- Export: `+req.Title)
	_, _ = fmt.Fprintln(&b, `-- Table: `+table)
	_, _ = fmt.Fprintln(&b)
	if len(req.Rows) == 0 {
		b.WriteString("-- (no data)\n")
		return []byte(b.String()), nil
	}
	cols := make([]string, len(req.Columns))
	for i, c := range req.Columns {
		if !sqlIdentifierPattern.MatchString(c.Key) {
			return nil, fmt.Errorf(`非法导出列名：%q`, c.Key)
		}
		cols[i] = c.Key
	}
	colSQL := strings.Join(cols, `, `)
	for _, row := range req.Rows {
		vals := make([]string, len(req.Columns))
		for i, c := range req.Columns {
			vals[i] = kitutility.SqlQuote(row[c.Key])
		}
		_, _ = fmt.Fprintln(&b, `INSERT INTO `+table+` (`+colSQL+`) VALUES (`+strings.Join(vals, `, `)+`);`)
	}
	return []byte(b.String()), nil
}

/** sqlIdentifier 清理表名与列名标识符 by:Leftyer dt:2024-08-06 */
func sqlIdentifier(raw, fallback string) string {
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	s := b.String()
	if s == `` {
		return fallback
	}
	if s[0] >= '0' && s[0] <= '9' {
		return fallback + `_` + s
	}
	return s
}
