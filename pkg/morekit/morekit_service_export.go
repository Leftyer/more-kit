/** morekit_service_export.go 导出服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import "context"

/** ExportService 无状态导出服务 */
type ExportService struct{}

/** ManExportService 创建导出服务 by:Leftyer dt:2024-08-06 */
func ManExportService() *ExportService { return &ExportService{} }

/** Export 按请求格式生成内存文件；需任一菜单带 DOWNLOAD 授权。rows 由前端传入且前端数据已受读权限分级，故不细分菜单域；若改为服务端取数必须改按菜单域收敛 by:Leftyer dt:2024-08-06 */
func (s *ExportService) Export(ctx context.Context, req ExportRequest) APIResult {
	if err := RequireActionCode(ctx, actCodeDownload); err != nil {
		return fail(err.Error())
	}
	return Export(req)
}

/** ExportAndSave destPath 非空时写入磁盘，否则返回内存文件；授权口径同 Export by:Leftyer dt:2024-08-06 */
func (s *ExportService) ExportAndSave(ctx context.Context, req ExportRequest, destPath string) APIResult {
	if err := RequireActionCode(ctx, actCodeDownload); err != nil {
		return fail(err.Error())
	}
	return ExportAndSave(req, destPath)
}
