/** morekit_service_sys_log.go 操作审计日志服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** SysLogService 审计日志服务封装 by:Leftyer dt:2024-08-06 */
type SysLogService struct{}

/** ManSysLogService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/** GetSysLogSingle 单条查询，查完由 SysLogEnrichInfo 补操作人信息 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogList 全量列表，附操作人信息 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog, ``, ``,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogCount 只查总数 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog)
}

/** GetSysLogPage 分页列表，附操作人信息 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** AddSysLog 新增日志，操作人由 kitrepository.CurrentOperatorID(ctx) 自动写入，标题按库表长度截断 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if dto.LogTitle == `` {
		return fail(`日志标题不能为空`)
	}
	dto.LogTitle = clipLogTitle(dto.LogTitle)
	dto.Operator = kitrepository.CurrentOperatorID(ctx)
	log := kitmapper.MapperSingle[kitrepository.SysLogDto, *kitrepository.SysLog](dto)
	if err := kitrepository.SysLogRepo(kitrepository.DBManager).Add(ctx, log); err != nil {
		return fail(`新增日志失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgCreateOK, Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log)}
}

/** EditSysLog 供管理员补录 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeEdit); err != nil {
		return fail(err.Error())
	}
	if dto.Id == `` {
		return fail(`日志ID不能为空`)
	}
	repo := kitrepository.SysLogRepo(kitrepository.DBManager)
	log, err := repo.GetSingle(ctx, kitrepository.SysLogDto{Id: dto.Id})
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail(`未查询到该日志`)
		}
		return fail(`查询日志失败：` + err.Error())
	}
	if dto.LogTitle != `` {
		log.LogTitle = clipLogTitle(dto.LogTitle)
	}
	if dto.LogDescription != `` {
		log.LogDescription = dto.LogDescription
	}
	if dto.Operator != `` {
		log.Operator = dto.Operator
	}
	if dto.LogLevel != 0 {
		log.LogLevel = dto.LogLevel
	}
	if dto.LogType != 0 {
		log.LogType = dto.LogType
	}
	if dto.Remark != `` {
		log.Remark = dto.Remark
	}
	if err := repo.Edit(ctx, log); err != nil {
		return fail(`编辑日志失败：` + err.Error())
	}
	return kitutility.APIResult{Code: 1, Message: msgUpdateOK, Data: kitmapper.MapperSingle[*kitrepository.SysLog, kitrepository.SysLogDto](log)}
}

/** RemoveSysLog 软删除 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), id, entitySysLog)
}

/** BatchRemoveSysLog 批量软删除 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudBatchRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), ids, entitySysLog)
}
