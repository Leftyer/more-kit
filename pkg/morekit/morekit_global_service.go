/* morekit_global_service.go 全局服务门面（缓存路径、系统信息、版本检查、动态表格
   CRUD） by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"fmt"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* manager.go : base generic manager (host-facing service layer, sits above Facade+Export Surface) by:Leftyer
   dt:2026-10-14 */
/* 登录上下文 CurrentUserInfo 已下沉至 kitrepository（crud.go），通过 Set/GetCurrentUserInfo
   访问 dt:2026-10-15 */

/* GlobalService: stateless HTTP-callable ops wrapper, built by ManGlobalService by:Leftyer dt:2026-10-14 */
type GlobalService struct{}

/* ManGlobalService : constructor for the global service singleton by:Leftyer dt:2026-10-14 */
func ManGlobalService() *GlobalService {
	return &GlobalService{}
}

/* GetCachePath : read runtime CachePath (feeds AppDataPath resolution) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetCachePath(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: msgFetchOK, Data: CachePath}
}

/* GetSysInfo : offline-guard -> reads sys_dict(PRODUCTNAME) over PG. by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetSysInfo(ctx context.Context) kitutility.APIResult {
	if !IsOnline {
		return kitutility.APIResult{Code: 0, Message: "离线"}
	}
	dict, err := kitrepository.SysDictRepo(kitrepository.PGDBManager).GetSingle(
		ctx, kitrepository.SysDictDto{Dickey: "PRODUCTNAME"},
	)
	if err != nil {
		Logger(fmt.Sprintf("[GetSysInfo] 配置查询失败: %v", err))
		return fail("获取系统信息失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: msgFetchOK, Data: map[string]any{"currentVersion": Version, "productName": dict.DicVal},
	}
}

/* GetFeatureFlags : surface runtime toggles (EnableShare / EnableApproval) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetFeatureFlags(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{
		Code: 1, Message: msgFetchOK,
		Data: map[string]any{"enableShare": EnableShare, "enableApproval": EnableApproval},
	}
}

/* CheckLatestVersion : delegate to version-check fn; wraps result in APIResult by:Leftyer dt:2026-10-14 */
func (s *GlobalService) CheckLatestVersion(ctx context.Context) kitutility.APIResult {
	latestVersion, hasUpdate, err := CheckLatestVersion(ctx, Version)
	if err != nil {
		return fail("检查新版本失败：" + err.Error())
	}
	return kitutility.APIResult{
		Code: 1, Message: "检查成功",
		Data: map[string]any{"currentVersion": Version, "latestVersion": latestVersion, "hasUpdate": hasUpdate},
	}
}

/* SyncCurrentUserInfo :
 * 1) re-fetch user from sqlite-DBManager (NOT PG)
 * 2) hydrate Roles/Orgs/Names via cross-repo map (UOR legacy)
 * 3) MUTATE global kitrepository.CurrentUserInfo (audit trail source + EnrichInfo feed)
 * by:Leftyer dt:2026-10-14 */
func (s *GlobalService) SyncCurrentUserInfo(
	ctx context.Context, model kitrepository.SysUserQuery,
) kitutility.APIResult {
	if model.Id == "" {
		return kitutility.APIResult{Code: 0, Message: "同步失败"}
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](model)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		user = kitmapper.MapperSingle[kitrepository.SysUserDto, *kitrepository.SysUser](dto)
	}
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = getUserRelevantInfo(ctx, user.Id)
	result.OrgList = getOrgListByUserId(ctx, user.Id)
	kitrepository.CurrentUserInfo = &result
	return kitutility.APIResult{Code: 1, Message: "同步成功", Data: result}
}

/* fail : shorthand error APIResult (Code:0 convention) by:Leftyer dt:2026-10-14 */
func fail(message string) kitutility.APIResult {
	return kitutility.APIResult{Code: 0, Message: message}
}

/* --- SysLog severity shims (level: 1=Debug,2=Info,3=Warn,4=Error) --- by:Leftyer dt:2026-10-14 */
func LogDebug(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 1, logType, title...)
}
func LogInfo(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 2, logType, title...)
}
func LogWarn(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 3, logType, title...)
}
func LogError(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 4, logType, title...)
}

/* Log: audit-log writer, title capped at 32 runes, goes to ManSysLogService().AddSysLog by:Leftyer dt:2026-10-14 */
func Log(ctx context.Context, msg string, logLevel int, logType int, title ...string) {
	if msg == "" {
		return
	}
	t := msg
	if len(title) > 0 && title[0] != "" {
		t = title[0]
	} else if len(msg) > 32 {
		t = msg[:32]
	}
	lv, lt := logLevel, logType
	if lv == 0 {
		lv = 1
	}
	if lt == 0 {
		lt = 1
	}
	ManSysLogService().AddSysLog(ctx, kitrepository.SysLogDto{LogTitle: t, LogLevel: lv, LogType: lt, LogDescription: msg})
}

/* isRoot: role-code membership check (super_admin / admin / root) over sqlite DBManager by:Leftyer dt:2026-10-14 */
func isRoot(ctx context.Context, roleIds []string) bool {
	if len(roleIds) == 0 {
		return false
	}
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{IdIn: roleIds})
	if err != nil {
		Logger(fmt.Sprintf("[isRoot] 查角色失败: %v", err))
		return false
	}
	adminCodes := map[string]bool{"super_admin": true, "admin": true, "root": true}
	for _, r := range list {
		if adminCodes[r.RoleCode] {
			return true
		}
	}
	return false
}

/* --- Dynamic Category CRUD (workspace = 工区 isolation predicate) --- by:Leftyer dt:2026-10-14 */

/* GetList : adjacency-list driven generic list. workspace non-empty => 工区 filter. by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetList(
	ctx context.Context, tag string, page, pageSize int, keyword, workspace string,
) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return kitrepository.GetCategoryDataList(ctx, tag, page, pageSize, keyword, workspace)
}

/* Add : workspace recorded as ownership marker by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Add(
	ctx context.Context, tag string, data map[string]any, workspace string,
) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitrepository.AddCategoryData(ctx, tag, data, workspace)
}

/* Import : file-path driven bulk load by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Import(ctx context.Context, tag, filePath, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if filePath == "" {
		return fail("导入文件不能为空")
	}
	return kitrepository.ImportCategoryData(ctx, tag, filePath, workspace)
}

/* Edit : workspace non-empty restricts mutation to own 工区 by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Edit(
	ctx context.Context, tag, id string, data map[string]any, workspace string,
) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if id == "" {
		return fail("ID 不能为空")
	}
	if len(data) == 0 {
		return fail("数据不能为空")
	}
	return kitrepository.EditCategoryData(ctx, tag, id, data, workspace)
}

/* Remove : supports single+batch. workspace non-empty = 工区 scoped delete by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Remove(ctx context.Context, tag string, ids []string, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(ids) == 0 {
		return fail("ID 列表不能为空")
	}
	return kitrepository.RemoveCategoryData(ctx, tag, ids, workspace)
}

/* GetColumns : serves frontend table schema from CategoryColumnMap (injected at bootstrap) by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetColumns(ctx context.Context, tag string) kitutility.APIResult {
	cols, ok := kitrepository.CategoryColumnMap[tag]
	if !ok {
		return fail("未知的 category tag")
	}
	return kitutility.APIResult{Code: 1, Message: "ok", Data: map[string]any{"columns": cols}}
}

/* ---------------- managerPublic.go : exported helpers for host app delegation ---------------- by:Leftyer
   dt:2026-10-14 */

/* Fail : exported alias of internal fail() by:Leftyer dt:2026-10-14 */
func Fail(message string) kitutility.APIResult { return fail(message) }

/* CrudGetSingle : public wrapper delegating to kitrepository.CrudGetSingle by:Leftyer dt:2026-10-14 */
func CrudGetSingle[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, repo, query, name, post...)
}

/* CrudGetList : public wrapper (sortField/sortType pass-through) by:Leftyer dt:2026-10-14 */
func CrudGetList[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name, sortField, sortType string,
	post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, repo, query, name, sortField, sortType, post...)
}

/* CrudGetCount : public wrapper by:Leftyer dt:2026-10-14 */
func CrudGetCount[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, repo, query, name)
}

/* CrudGetPage : public wrapper by:Leftyer dt:2026-10-14 */
func CrudGetPage[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, repo, query, name, post...)
}

/* CrudRemove : public wrapper by:Leftyer dt:2026-10-14 */
func CrudRemove[T any, D any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], id, name string,
) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, repo, id, name)
}

/* CrudBatchRemove : public wrapper by:Leftyer dt:2026-10-14 */
func CrudBatchRemove[T any, D any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], ids []string, name string,
) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, repo, ids, name)
}
