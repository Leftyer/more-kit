/** services.go 标准服务清单 by:Leftyer dt:2024-08-06 */

package moreshell

import (
	"github.com/LeftyerPro/more-kit/pkg/morekit"
	"github.com/wailsapp/wails/v3/pkg/application"
)

/** StandardServices 系统底座服务，追加各应用自有服务 by:Leftyer dt:2024-08-06 */
func StandardServices(extra ...application.Service) []application.Service {
	base := []application.Service{
		application.NewService(morekit.ManExportService()),
		application.NewService(morekit.ManGlobalService()),
		application.NewService(morekit.ManSysService()),
		application.NewService(morekit.ManSysUserService()),
		application.NewService(morekit.ManSysDictService()),
		application.NewService(morekit.ManSysCategoryService()),
		application.NewService(morekit.ManSysRoleService()),
		application.NewService(morekit.ManSysRolePermisService()),
		application.NewService(morekit.ManSysActionService()),
		application.NewService(morekit.ManSysLogService()),
		application.NewService(morekit.ManSysOrgService()),
		application.NewService(morekit.ManSysUserOrgRoleService()),
		application.NewService(morekit.ManBizApprovalService()),
		application.NewService(morekit.ManBizApprovalFlowService()),
		application.NewService(morekit.ManBizApprovalFlowNodeService()),
		application.NewService(morekit.ManBizApprovalTaskService()),
		application.NewService(morekit.ManBizApprovalRecordService()),
	}
	return append(base, extra...)
}
