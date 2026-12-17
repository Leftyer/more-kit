/** kitexport.go 通用导出：请求模型、格式清单、四种格式构建与内存交付 by:Leftyer dt:2024-08-06 */

package kitexport

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/LeftyerPro/more-kit/internal/kitexcel"
	"github.com/LeftyerPro/more-kit/internal/kitfile"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** DefaultTitle 未指定标题时的导出文件名 by:Leftyer dt:2024-08-06 */
const DefaultTitle = `export`

/** DefaultSheet 未指定工作表时的默认工作表名 by:Leftyer dt:2024-08-06 */
const DefaultSheet = `Sheet1`

/** 导出格式名与文件扩展名同值 by:Leftyer dt:2024-08-06 */
const (
	exportXLSX = `xlsx`
	exportCSV  = `csv`
	exportJSON = `json`
	exportSQL  = `sql`
)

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

/** ExportFormats 返回 Excel、CSV、JSON、SQL 的扩展名和 MIME 描述 by:Leftyer dt:2024-08-06 */
func ExportFormats() kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: `查询成功`, Data: []ExportFormatInfo{
		{Value: `excel`, Label: `Excel（.xlsx）`, Ext: exportXLSX, Mime: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`},
		{Value: exportCSV, Label: `CSV（.csv）`, Ext: exportCSV, Mime: `text/csv; charset=utf-8`},
		{Value: exportJSON, Label: `JSON（.json）`, Ext: exportJSON, Mime: `application/json; charset=utf-8`},
		{Value: exportSQL, Label: `SQL（.sql）`, Ext: exportSQL, Mime: `application/sql; charset=utf-8`},
	}}
}

/** Export 按 Format 生成对应格式的内存文件 by:Leftyer dt:2024-08-06 */
func Export(req ExportRequest) kitutility.APIResult {
	if req.Title == `` {
		req.Title = DefaultTitle
	}
	if req.Sheet == `` {
		req.Sheet = DefaultSheet
	}
	if len(req.Columns) == 0 {
		return kitutility.Fail(`列定义不能为空`)
	}
	var (
		data      []byte
		mime, ext string
		err       error
	)
	switch strings.ToLower(req.Format) {
	case `excel`, exportXLSX:
		data, err = buildExcel(req)
		mime, ext = `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`, exportXLSX
	case exportCSV:
		data, err = buildCSV(req)
		mime, ext = `text/csv; charset=utf-8`, exportCSV
	case exportJSON:
		data, err = buildJSON(req)
		mime, ext = `application/json; charset=utf-8`, exportJSON
	case exportSQL:
		data, err = buildSQL(req)
		mime, ext = `application/sql; charset=utf-8`, exportSQL
	default:
		return kitutility.Fail(`不支持的导出格式：` + req.Format)
	}
	if err != nil {
		return kitutility.Fail(`导出失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `导出成功`, Data: ExportResult{FileName: fmt.Sprintf(`%s.%s`, kitfile.SafeFileName(req.Title), ext), MimeType: mime, Data: data}}
}

/** ExportAndSave 在 destPath 非空时写入磁盘，为空时返回内存数据 by:Leftyer dt:2024-08-06 */
func ExportAndSave(req ExportRequest, destPath string) kitutility.APIResult {
	res := Export(req)
	if res.Code != 1 {
		return kitutility.Fail(res.Message)
	}
	result, ok := res.Data.(ExportResult)
	if !ok || len(result.Data) == 0 {
		return kitutility.Fail(`生成文件数据为空`)
	}
	if destPath == `` {
		return kitutility.APIResult{Code: 1, Message: `导出成功`, Data: result}
	}
	if err := kitfile.WriteAtomic(destPath, result.Data, 0o644); err != nil {
		return kitutility.Fail(`写入文件失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: `保存成功`, Data: map[string]string{`path`: destPath}}
}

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

/** buildCSV 按列定义生成带 BOM 的 CSV by:Leftyer dt:2024-08-06 */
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

/** buildJSON 将完整导出请求中的交付字段序列化为 JSON by:Leftyer dt:2024-08-06 */
func buildJSON(req ExportRequest) ([]byte, error) {
	return json.Marshal(map[string]any{`title`: req.Title, `columns`: req.Columns, `rows`: req.Rows})
}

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
