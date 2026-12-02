/* morekit_service_sys_log.go 操作审计日志服务门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* service_sys_log.go : system manager - operation audit log by:Leftyer dt:2026-10-14 */

/* SysLogService : audit log service wrapper by:Leftyer dt:2026-10-14 */
type SysLogService struct{}

/* ManSysLogService : constructor by:Leftyer dt:2026-10-14 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/* GetSysLogSingle : single query with post-hook SysLogEnrichInfo by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* GetSysLogList : full list with enrich by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog, "", "",
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* GetSysLogCount : count only by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog)
}

/* GetSysLogPage : paged with enrich by:Leftyer dt:2026-10-14 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/* AddSysLog : Operator auto-stamped from kitrepository.GetCurrentUserInfo().Id by:Leftyer dt:2026-10-14 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.LogTitle == "" {
		return fail("日志标题不能为空")
	}
	dto.Operator = kitrepository.GetCurrentUserInfo().Id
	log := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Add(ctx, log); err != nil {
		return fail("新增日志失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgCreateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log),
	}
}

/* EditSysLog : admin backfill path, logs normally immutable by:Leftyer dt:2026-10-14 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.Id == "" {
		return fail("日志ID不能为空")
	}
	if _, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetSingle(
		ctx, kitrepository.SysLogDto{Id: dto.Id},
	); err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该日志")
		}
		return fail("查询日志失败：" + err.Error())
	}
	updateLog := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Edit(ctx, updateLog); err != nil {
		return fail("编辑日志失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgUpdateOK,
		Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](updateLog),
	}
}

/* RemoveSysLog : soft delete by:Leftyer dt:2026-10-14 */
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), id, entitySysLog)
}

/* BatchRemoveSysLog : soft delete batch by:Leftyer dt:2026-10-14 */
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), ids, entitySysLog)
}
