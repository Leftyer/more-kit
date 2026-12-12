/** morekit_service_sys_log.go 操作审计日志服务门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** LogRetainDays 审计日志保留窗口（天）：窗口内的日志拒绝删除，避免掩灭近期证据；整库重置走系统上下文不受此限 by:Leftyer dt:2024-08-06 */
const LogRetainDays = 90

/** logRemoveGuard 删除审计日志的闸门：仅保留账号或系统调用可删，且只放行超出保留窗口的记录；返回可删 id 与需回给调用方的附加说明 by:Leftyer dt:2024-08-06 */
func logRemoveGuard(ctx context.Context, ids []string) ([]string, string) {
	if len(ids) == 0 {
		return nil, `日志ID不能为空`
	}
	system := kitrepository.IsSystemContext(ctx)
	u := kitrepository.CurrentUser(ctx)
	if !system && (u == nil || u.UserId() == ``) {
		return nil, `未登录或会话已失效，请重新登录`
	}
	if !system && !isRootUser(u.AccountType, u.UserId()) {
		return nil, `仅超级管理员可删除审计日志`
	}
	rows, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysLogDto{IdIn: ids})
	if err != nil {
		return nil, `查询日志失败：` + err.Error()
	}
	if len(rows) == 0 {
		return nil, `未查询到可删除的日志`
	}
	cutoff := time.Now().AddDate(0, 0, -LogRetainDays).Format(`2006-01-02 15:04:05`)
	allowed, kept := make([]string, 0, len(rows)), 0
	for _, r := range rows {
		if r.CTime > cutoff {
			kept++
			continue
		}
		allowed = append(allowed, r.Id)
	}
	if len(allowed) == 0 {
		return nil, fmt.Sprintf(`最近 %d 天的审计日志受保留策略保护，不允许删除`, LogRetainDays)
	}
	note := ``
	if kept > 0 {
		note = fmt.Sprintf(`，另有 %d 条处于 %d 天保留期内未删除`, kept, LogRetainDays)
	}
	return allowed, note
}

/** SysLogService 审计日志服务封装 by:Leftyer dt:2024-08-06 */
type SysLogService struct{}

/** ManSysLogService 构造函数 by:Leftyer dt:2024-08-06 */
func ManSysLogService() *SysLogService {
	return &SysLogService{}
}

/** GetSysLogSingle 单条查询，查完由 SysLogEnrichInfo 补操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogSingle(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetSingle(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogList 全量列表，附操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogList(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetList(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog, ``, ``,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** GetSysLogCount 只查总数；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogCount(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetCount(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog)
}

/** GetSysLogPage 分页列表，附操作人信息；需 LogInfoView|VIEW by:Leftyer dt:2024-08-06 */
func (s *SysLogService) GetSysLogPage(ctx context.Context, query kitrepository.SysLogQuery) kitutility.APIResult {
	if err := requireReadPermis(ctx, `LogInfoView`, actCodeView); err != nil {
		return fail(err.Error())
	}
	return kitrepository.CrudGetPage(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), query, entitySysLog,
		func(items []*kitrepository.SysLogDto) { kitrepository.SysLogEnrichInfo(ctx, items) })
}

/** AddSysLog 绑定层唯一写入入口：只接受系统上下文，桌面端经 Wails 绑定伪造审计记录一律拒绝，服务端内部写走 addSysLog by:Leftyer dt:2024-08-06 */
func (s *SysLogService) AddSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if !kitrepository.IsSystemContext(ctx) {
		return fail(`审计日志只允许服务端内部写入`)
	}
	return s.addSysLog(ctx, dto)
}

/** addSysLog 内部写入：操作人由 kitrepository.CurrentOperatorID(ctx) 取真实业务上下文，标题按库表长度截断，非导出方法不进绑定 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) addSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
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

/** EditSysLog 审计内容补录：只允许超级管理员或系统上下文，普通账号即便持有菜单编辑权限也不得改写历史审计文本 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) EditSysLog(ctx context.Context, dto kitrepository.SysLogDto) kitutility.APIResult {
	if err := requireRootOrSystem(ctx, `仅超级管理员可修改审计日志`); err != nil {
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

/** RemoveSysLog 软删除：仅保留账号、且仅限超出保留窗口的记录 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) RemoveSysLog(ctx context.Context, id string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	allowed, note := logRemoveGuard(ctx, []string{id})
	if allowed == nil {
		return fail(note)
	}
	res := kitrepository.CrudRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), id, entitySysLog)
	if res.Code == 1 {
		res.Message = msgDeleteOK + note
	}
	return res
}

/** BatchRemoveSysLog 批量软删除：同上闸门，窗口内记录跳过并回明确条数 by:Leftyer dt:2024-08-06 */
func (s *SysLogService) BatchRemoveSysLog(ctx context.Context, ids []string) kitutility.APIResult {
	if err := requirePermis(ctx, `LogInfoView`, actCodeDelete); err != nil {
		return fail(err.Error())
	}
	allowed, note := logRemoveGuard(ctx, ids)
	if allowed == nil {
		return fail(note)
	}
	res := kitrepository.CrudBatchRemove(ctx, kitrepository.SysLogRepo(kitrepository.DBManager), allowed, entitySysLog)
	if res.Code == 1 {
		res.Message = fmt.Sprintf(`已删除 %d 条日志`, len(allowed)) + note
	}
	return res
}
