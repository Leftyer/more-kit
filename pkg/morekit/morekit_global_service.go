/* morekit_global_service.go 全局服务门面（缓存路径、系统信息、版本检查、动态表格
   CRUD） by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"errors"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* 本文件是宿主可调用的全局服务层，位于门面之上，提供缓存路径与动态表 CRUD
   by:Leftyer dt:2026-10-14 */
/* 登录上下文 CurrentUserInfo 已下沉至 kitrepository（crud.go），通过 Set/GetCurrentUserInfo
   访问 dt:2026-10-15 */

/* GlobalService 无状态的全局操作封装，由 ManGlobalService 构造 by:Leftyer dt:2026-10-14 */
type GlobalService struct{}

/* maxPageSize 通用分页单页上限，防前端传超大 pageSize 一次拉全表 by:Leftyer dt:2026-12-03 */
const maxPageSize = 500

/* rootRoleCodes 拥有管理权限的角色编码，isRoot 共用同一份集合 by:Leftyer dt:2026-12-03 */
var rootRoleCodes = map[string]bool{"super_admin": true, "admin": true, "root": true}

/* ManGlobalService 构造全局服务实例 by:Leftyer dt:2026-10-14 */
func ManGlobalService() *GlobalService {
	return &GlobalService{}
}

/* GetCachePath 读取运行时缓存路径（AppDataPath 据此解析） by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetCachePath(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{Code: 1, Message: msgFetchOK, Data: CachePath}
}

/* GetSysInfo 先查本地 sys_dict（离线可用），在线时才回落到 PG by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetSysInfo(ctx context.Context) kitutility.APIResult {
	productName := ""
	/* sqlite 查失败要留痕：只把"没配过"当空值，真出错不能静默退化成空白产品名 */
	if kitrepository.DBManager != nil {
		dict, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetSingle(
			ctx, kitrepository.SysDictDto{Dickey: "PRODUCTNAME"},
		)
		if err == nil {
			productName = dict.DicVal
		} else if !errors.Is(err, kitrepository.ErrRecordNotFound) {
			Logger("[GetSysInfo] 本地配置查询失败: %v", err)
		}
	}
	if productName == "" && IsOnline && kitrepository.PGDBManager != nil {
		if dict, err := kitrepository.SysDictRepo(kitrepository.PGDBManager).GetSingle(
			ctx, kitrepository.SysDictDto{Dickey: "PRODUCTNAME"},
		); err == nil {
			productName = dict.DicVal
		} else {
			Logger("[GetSysInfo] 配置查询失败: %v", err)
		}
	}
	return kitutility.APIResult{
		Code: 1, Message: msgFetchOK, Data: map[string]any{"currentVersion": Version, "productName": productName},
	}
}

/* GetFeatureFlags 返回运行时开关（共享 / 审批） by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetFeatureFlags(ctx context.Context) kitutility.APIResult {
	return kitutility.APIResult{
		Code: 1, Message: msgFetchOK,
		Data: map[string]any{"enableShare": EnableShare, "enableApproval": EnableApproval},
	}
}

/* CheckLatestVersion 转调版本检查函数，结果封装为 APIResult by:Leftyer dt:2026-10-14 */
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

/* SyncCurrentUserInfo 刷新当前操作人快照：
 * 1) 从 sqlite 的 DBManager 重查用户（不走 PG）；查不到或查失败一律失败返回，不伪造空快照
 * 2) 经跨仓映射补齐角色/组织及名称
 * 3) 覆写全局 kitrepository.CurrentUserInfo（审计与 EnrichInfo 的数据源）
 * by:Leftyer dt:2026-12-03 */
func (s *GlobalService) SyncCurrentUserInfo(
	ctx context.Context, model kitrepository.SysUserQuery,
) kitutility.APIResult {
	if model.Id == "" {
		return kitutility.APIResult{Code: 0, Message: "同步失败"}
	}
	/* 已建立快照后只允许同步本人：防止前端把全局当前用户切成他人；
	   首次登录时快照为空，必须允许以此建立初始值（口令已在登录接口校验） */
	if current := kitrepository.GetCurrentUserInfo(); current != nil && current.Id != model.Id {
		return fail("只能同步当前登录用户的信息")
	}
	dto := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](model)
	user, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, dto)
	if err != nil {
		if errors.Is(err, kitrepository.ErrRecordNotFound) {
			return fail("未查询到该用户，无法同步登录快照")
		}
		return fail("同步用户信息失败：" + err.Error())
	}
	/* 出接口前清口令：本函数是仓储层唯一漏掉清理的出口，不清会把 bcrypt 哈希带给前端 */
	kitrepository.CleanSysUserPwd(user)
	result := kitmapper.MapperSingle[*kitrepository.SysUser, kitrepository.SysUserQuery](user)
	roles, orgs, roleNames, orgNames, err := getUserRelevantInfo(ctx, user.Id)
	if err != nil {
		return fail("读取用户角色信息失败：" + err.Error())
	}
	result.Roles, result.Orgs, result.RoleNames, result.OrgNames = roles, orgs, roleNames, orgNames
	result.OrgList = getOrgListByUserId(ctx, user.Id)
	kitrepository.SetCurrentUserInfo(&result)
	return kitutility.APIResult{Code: 1, Message: "同步成功", Data: result}
}

/* fail 快捷构造失败结果（Code 为 0 的约定） by:Leftyer dt:2026-10-14 */
func fail(message string) kitutility.APIResult {
	return kitutility.APIResult{Code: 0, Message: message}
}

/* --- 审计日志级别：1=调试 2=信息 3=警告 4=错误，见 Log --- by:Leftyer dt:2026-10-14 */
func LogInfo(ctx context.Context, msg string, logType int, title ...string) {
	Log(ctx, msg, 2, logType, title...)
}

/* logTitleMax 审计日志标题库表长度上限，显式标题与消息截断共用 by:Leftyer dt:2026-12-04 */
const logTitleMax = 32

/* clipLogTitle 标题按字符（不是字节）截到库表长度，PG 的 varchar(32) 超长会让整条日志写库失败 by:Leftyer dt:2026-12-04 */
func clipLogTitle(t string) string {
	if runes := []rune(t); len(runes) > logTitleMax {
		return string(runes[:logTitleMax])
	}
	return t
}

/* Log 写审计日志，标题超过 32 字截断（显式标题同规则），最终由 ManSysLogService().AddSysLog 落库 by:Leftyer dt:2026-10-14 */
func Log(ctx context.Context, msg string, logLevel int, logType int, title ...string) {
	if msg == "" {
		return
	}
	t := msg
	if len(title) > 0 && title[0] != "" {
		t = title[0]
	}
	t = clipLogTitle(t)
	if logLevel == 0 {
		logLevel = 1
	}
	if logType == 0 {
		logType = 1
	}
	/* 审计日志落库失败不能再静默，否则"日志丢了"这件事本身查不到 */
	if res := ManSysLogService().AddSysLog(
		ctx, kitrepository.SysLogDto{LogTitle: t, LogLevel: logLevel, LogType: logType, LogDescription: msg},
	); res.Code != 1 {
		Logger("[Log] 审计日志落库失败: %v", res.Message)
	}
}

/* isRoot 判断角色编码是否属于管理角色（super_admin / admin / root），走 sqlite by:Leftyer dt:2026-10-14 */
func isRoot(ctx context.Context, roleIds []string) bool {
	if len(roleIds) == 0 {
		return false
	}
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{IdIn: roleIds})
	if err != nil {
		Logger("[isRoot] 查角色失败: %v", err)
		return false
	}
	for _, r := range list {
		if rootRoleCodes[r.RoleCode] {
			return true
		}
	}
	return false
}

/* --- 动态分类表 CRUD（workspace 即工区隔离条件） --- by:Leftyer dt:2026-10-14 */

/* GetList 按邻接表列定义做通用分页查询；workspace 非空时追加工区过滤 by:Leftyer dt:2026-10-14 */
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
	/* 上限兜住后端内存：前端传 pageSize=100000 时不许一次拉全表 by:Leftyer dt:2026-12-03 */
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return kitrepository.GetCategoryDataList(ctx, tag, page, pageSize, keyword, workspace)
}

/* Add 新增记录，workspace 作为归属标记写入 by:Leftyer dt:2026-10-14 */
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

/* Import 按文件路径批量导入 by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Import(ctx context.Context, tag, filePath, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if filePath == "" {
		return fail("导入文件不能为空")
	}
	return kitrepository.ImportCategoryData(ctx, tag, filePath, workspace)
}

/* Edit 修改记录；workspace 非空时只能改本工区的数据 by:Leftyer dt:2026-10-14 */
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

/* Remove 支持单条与批量删除；workspace 非空时限定工区 by:Leftyer dt:2026-10-14 */
func (s *GlobalService) Remove(ctx context.Context, tag string, ids []string, workspace string) kitutility.APIResult {
	if tag == "" {
		return fail("tag 不能为空")
	}
	if len(ids) == 0 {
		return fail("ID 列表不能为空")
	}
	return kitrepository.RemoveCategoryData(ctx, tag, ids, workspace)
}

/* GetColumns 返回前端表格列定义，数据来自启动期注入的 CategoryColumnMap by:Leftyer dt:2026-10-14 */
func (s *GlobalService) GetColumns(ctx context.Context, tag string) kitutility.APIResult {
	cols := kitrepository.CategoryColumns(tag)
	if cols == nil {
		return fail("未知的 category tag")
	}
	return kitutility.APIResult{Code: 1, Message: "ok", Data: map[string]any{"columns": cols}}
}

/* ---------------- 对外助手：供宿主应用转调 ---------------- by:Leftyer dt:2026-10-14 */

/* Fail 内部 fail 的导出别名 by:Leftyer dt:2026-10-14 */
func Fail(message string) kitutility.APIResult { return fail(message) }

/* CrudGetSingle 转调 kitrepository.CrudGetSingle 的公开封装 by:Leftyer dt:2026-10-14 */
func CrudGetSingle[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetSingle(ctx, repo, query, name, post...)
}

/* CrudGetList 公开封装，透传 sortField/sortType by:Leftyer dt:2026-10-14 */
func CrudGetList[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name, sortField, sortType string,
	post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetList(ctx, repo, query, name, sortField, sortType, post...)
}

/* CrudGetCount 公开封装 by:Leftyer dt:2026-10-14 */
func CrudGetCount[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string,
) kitutility.APIResult {
	return kitrepository.CrudGetCount(ctx, repo, query, name)
}

/* CrudGetPage 公开封装 by:Leftyer dt:2026-10-14 */
func CrudGetPage[T any, D any, Q any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], query Q, name string, post ...func([]*D),
) kitutility.APIResult {
	return kitrepository.CrudGetPage(ctx, repo, query, name, post...)
}

/* CrudRemove 公开封装 by:Leftyer dt:2026-10-14 */
func CrudRemove[T any, D any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], id, name string,
) kitutility.APIResult {
	return kitrepository.CrudRemove(ctx, repo, id, name)
}

/* CrudBatchRemove 公开封装 by:Leftyer dt:2026-10-14 */
func CrudBatchRemove[T any, D any](
	ctx context.Context, repo kitrepository.IBaseRepository[T, D], ids []string, name string,
) kitutility.APIResult {
	return kitrepository.CrudBatchRemove(ctx, repo, ids, name)
}
