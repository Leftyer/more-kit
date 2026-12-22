/** morekit_api_reply.go 门面对外统一的 API 回复文案与排序默认值 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 回复文案在 20 多个服务门面里重复出现，统一在此维护，避免同一动作在不同接口返回不同措辞；查询成功取自 kitrepository.MsgQueryOK by:Leftyer dt:2026-12-22 */
const (
	msgQueryOK       = kitrepository.MsgQueryOK
	msgCreateOK      = `新增成功`
	msgUpdateOK      = `编辑成功`
	msgDeleteOK      = `删除成功`
	msgBatchDeleteOK = `批量删除成功`
	msgFetchOK       = `获取成功`
)

/** 列表查询的默认排序列与方向，DB 列名是 snake_case，不能改成驼峰；ctime 取自 kitrepository.ColCTime by:Leftyer dt:2026-12-22 */
const (
	colCTime  = kitrepository.ColCTime
	orderAsc  = `asc`
	orderDesc = `desc`
)

/** 各业务实体在 CRUD 门面中的统一名称，避免同文件内多次重复中文字面量 by:Leftyer dt:2024-08-06 */
const (
	entityApprovalFlow     = `审批链`
	entityApprovalFlowNode = `审批链节点`
	entityApprovalTask     = `审批任务`
	entitySysLog           = `日志`
)
