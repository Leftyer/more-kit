/** morekit_export.go 多格式导出与导出服务门面 */

package morekit

import (
	"context"

	"github.com/Leftyer/more-kit/internal/kitexport"
)

type (
	/** 导出列与数据键映射 */
	ExportColumn = kitexport.ExportColumn
	/** 统一导出请求 */
	ExportRequest = kitexport.ExportRequest
	/** 内存文件及其下载元数据 */
	ExportResult = kitexport.ExportResult
	/** 可选导出格式描述 */
	ExportFormatInfo = kitexport.ExportFormatInfo
)

/** 返回前端可选的四种导出格式 */
func ExportFormats() APIResult { return kitexport.ExportFormats() }

/** 按请求格式生成内存文件 */
func Export(req ExportRequest) APIResult { return kitexport.Export(req) }

/** 返回内存文件，或在 destPath 非空时写入磁盘 */
func ExportAndSave(req ExportRequest, destPath string) APIResult {
	return kitexport.ExportAndSave(req, destPath)
}

/** 无状态导出服务 */
type ExportService struct{}

/** 创建导出服务 */
func ManExportService() *ExportService { return &ExportService{} }

/** 返回前端可选导出格式，纯字典查询不需授权 */
func (s *ExportService) ExportFormats(ctx context.Context) APIResult { return ExportFormats() }

/** 按请求格式生成内存文件；需任一菜单带 DOWNLOAD 授权。rows 由前端传入且前端数据已受读权限分级，故不细分菜单域；若改为服务端取数必须改按菜单域收敛 */
func (s *ExportService) Export(ctx context.Context, req ExportRequest) APIResult {
	if err := RequireActionCode(ctx, actCodeDownload); err != nil {
		return fail(err.Error())
	}
	return Export(req)
}

/** destPath 非空时写入磁盘，否则返回内存文件；授权口径同 Export */
func (s *ExportService) ExportAndSave(ctx context.Context, req ExportRequest, destPath string) APIResult {
	if err := RequireActionCode(ctx, actCodeDownload); err != nil {
		return fail(err.Error())
	}
	return ExportAndSave(req, destPath)
}
