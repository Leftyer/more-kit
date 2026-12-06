/** kitexport_dispatch.go 导出格式分发、内存交付与另存为 by:Leftyer dt:2024-08-06 */

package kitexport

import (
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitfile"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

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
