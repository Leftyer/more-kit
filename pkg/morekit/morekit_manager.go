/** morekit_manager.go 管理器运行时配置与系统/审批类型别名门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** SetDBManager 注入 sqlite 版 DBManager（单例接线） by:Leftyer dt:2024-08-06 */
func SetDBManager(db DBer) { kitrepository.SetDBManager(db) }

/** BizDB 私有业务库句柄：只放宿主自有表，公共库仍走 kitrepository.DBManager by:Leftyer dt:2026-12-16 */
var BizDB DBer

/** SetBizDBManager 注入私有业务库句柄，宿主自有表统一取该连接 by:Leftyer dt:2026-12-16 */
func SetBizDBManager(db DBer) { BizDB = db }

/** SysDB 公共库句柄：sys_* 与审批域专用，模块重置与系统维护一律走这里 by:Leftyer dt:2026-12-16 */
func SysDB() DBer { return kitrepository.DBManager }

/** SetPGDBManager 注入 postgresql 版 DBManager（双数据库方言支持） by:Leftyer dt:2024-08-06 */
func SetPGDBManager(db DBer) { kitrepository.SetPGDBManager(db) }

/** SetCurrentUserInfo 写入全局登录上下文（桌面端单用户专用，API 端请用 WithCurrentUser） by:Leftyer dt:2024-08-06 */
func SetCurrentUserInfo(u *SysUserQuery) { kitrepository.SetCurrentUserInfo(u) }

/** GetCurrentUserInfo 读取全局登录快照；API 端请改用 CurrentUser(ctx) 以隔离并发身份 by:Leftyer dt:2024-08-06 */
func GetCurrentUserInfo() *SysUserQuery { return kitrepository.GetCurrentUserInfo() }

/** WithCurrentUser 写入请求级当前用户，API 端按 JWT 注入后服务内部优先取它 by:Leftyer dt:2024-08-06 */
func WithCurrentUser(ctx context.Context, u *SysUserQuery) context.Context {
	return kitrepository.WithCurrentUser(ctx, u)
}

/** CurrentUser 读取当前用户：ctx 优先，全局兜底；系统上下文只认 ctx by:Leftyer dt:2024-08-06 */
func CurrentUser(ctx context.Context) *SysUserQuery { return kitrepository.CurrentUser(ctx) }

/** SystemContext 标记 ctx 为系统调用：授权在无登录态下放行，且不继承进程级登录快照；匿名注册等准入必须使用 by:Leftyer dt:2024-08-06 */
func SystemContext(ctx context.Context) context.Context { return kitrepository.SystemContext(ctx) }

/** ColumnMeta 类型别名再导出，宿主无需直接导入 kitrepository by:Leftyer dt:2024-08-06 */
type ColumnMeta = kitrepository.ColumnMeta

/** SetCategoryColumnMap 注入分类表邻接表列定义，供 SysCategory 动态查询；与注册表共用写锁 by:Leftyer dt:2024-08-06 */
func SetCategoryColumnMap(m map[string][]ColumnMeta) { kitrepository.SetCategoryColumns(m) }

/**---------------  系统域类型导出 --------------- by:Leftyer dt:2024-08-06 */
/** IAM 域类型的再导出面。 全部是类型别名（=）而非新结构体，内存布局仍在 kitrepository。 by:Leftyer dt:2024-08-06 */
type (
	SysAction           = kitrepository.SysAction
	SysActionDto        = kitrepository.SysActionDto
	SysActionQuery      = kitrepository.SysActionQuery
	SysCategory         = kitrepository.SysCategory
	SysCategoryDto      = kitrepository.SysCategoryDto
	SysCategoryQuery    = kitrepository.SysCategoryQuery
	SysDict             = kitrepository.SysDict
	SysDictDto          = kitrepository.SysDictDto
	SysDictQuery        = kitrepository.SysDictQuery
	SysLog              = kitrepository.SysLog
	SysLogDto           = kitrepository.SysLogDto
	SysLogQuery         = kitrepository.SysLogQuery
	SysOrg              = kitrepository.SysOrg
	SysOrgDto           = kitrepository.SysOrgDto
	SysOrgQuery         = kitrepository.SysOrgQuery
	SysRole             = kitrepository.SysRole
	SysRoleDto          = kitrepository.SysRoleDto
	SysRoleQuery        = kitrepository.SysRoleQuery
	SysRolePermis       = kitrepository.SysRolePermis
	SysRolePermisDto    = kitrepository.SysRolePermisDto
	SysRolePermisQuery  = kitrepository.SysRolePermisQuery
	SysUser             = kitrepository.SysUser
	SysUserDto          = kitrepository.SysUserDto
	SysUserQuery        = kitrepository.SysUserQuery
	SysUserOrgRole      = kitrepository.SysUserOrgRole
	SysUserOrgRoleDto   = kitrepository.SysUserOrgRoleDto
	SysUserOrgRoleQuery = kitrepository.SysUserOrgRoleQuery
)

/** 审批流类型的再导出面。 由启动期 EnableApproval 开关控制；精简部署下相关表可能不存在。 by:Leftyer dt:2024-08-06 */
type (
	BizApproval              = kitrepository.BizApproval
	BizApprovalDto           = kitrepository.BizApprovalDto
	BizApprovalQuery         = kitrepository.BizApprovalQuery
	BizApprovalFlow          = kitrepository.BizApprovalFlow
	BizApprovalFlowDto       = kitrepository.BizApprovalFlowDto
	BizApprovalFlowQuery     = kitrepository.BizApprovalFlowQuery
	BizApprovalFlowNode      = kitrepository.BizApprovalFlowNode
	BizApprovalFlowNodeDto   = kitrepository.BizApprovalFlowNodeDto
	BizApprovalFlowNodeQuery = kitrepository.BizApprovalFlowNodeQuery
	BizApprovalRecord        = kitrepository.BizApprovalRecord
	BizApprovalRecordDto     = kitrepository.BizApprovalRecordDto
	BizApprovalRecordQuery   = kitrepository.BizApprovalRecordQuery
	BizApprovalTask          = kitrepository.BizApprovalTask
	BizApprovalTaskDto       = kitrepository.BizApprovalTaskDto
	BizApprovalTaskQuery     = kitrepository.BizApprovalTaskQuery
)

/** 运行期可改写的开关走原子量，其余只在启动期赋值 by:Leftyer dt:2024-08-06 */
var (
	CachePath   string
	Version     = `v1.0.0`
	IsOnline    = false
	EnableShare = true
)

/** Logger 默认走标准库 log.Printf，可用 SetManagerLogger 替换 by:Leftyer dt:2024-08-06 */
var Logger = log.Printf

/** SetCachePath 设置缓存根目录，AppDataPath 据此解析 by:Leftyer dt:2024-08-06 */
func SetCachePath(p string) { CachePath = p }

/** SetVersion 设置应用版本号，CheckLatestVersion 会与 sys_dict 中的值比对 by:Leftyer dt:2024-08-06 */
func SetVersion(v string) { Version = v }

/** SetIsOnline 控制是否发起网络请求（含 CheckLatestVersion），离线模式直接返回 by:Leftyer dt:2024-08-06 */
func SetIsOnline(b bool) { IsOnline = b }

/** SetFeatureFlags 开关领域功能；审批关闭时不需要 BizApproval 相关表，运行期切换走原子写 by:Leftyer dt:2024-08-06 */
func SetFeatureFlags(share, approval bool) {
	EnableShare = share
	approvalOn.Store(approval)
}

/** ApprovalEnabled 读审批开关，运行期切换即时可见 by:Leftyer dt:2024-08-06 */
func ApprovalEnabled() bool { return approvalOn.Load() }

/** 审批开关的原子镜像；宿主不改它，只经 SetFeatureFlags 写 by:Leftyer dt:2024-08-06 */
var approvalOn atomic.Bool

/** 开关类字典变更后的重载钩子；未注册表示宿主不支持热生效 by:Leftyer dt:2024-08-06 */
var (
	featureHookMu sync.RWMutex
	featureHook   func(context.Context) error
)

/** SetFeatureFlagHook 注册开关重载器，宿主启动后注入，参数为当前上下文 by:Leftyer dt:2024-08-06 */
func SetFeatureFlagHook(fn func(context.Context) error) {
	featureHookMu.Lock()
	defer featureHookMu.Unlock()
	featureHook = fn
}

/** ReloadFeatureFlags 触发一次开关重载；未注册钩子直接返回 nil by:Leftyer dt:2024-08-06 */
func ReloadFeatureFlags(ctx context.Context) error {
	featureHookMu.RLock()
	fn := featureHook
	featureHookMu.RUnlock()
	if fn == nil {
		return nil
	}
	return fn(ctx)
}

/** reloadApprovalFlag 字典写入命中审批键时即时重载，其余键直接跳过 by:Leftyer dt:2024-08-06 */
func reloadApprovalFlag(ctx context.Context, dickey string) error {
	if dickey != approvalFlagKey {
		return nil
	}
	return ReloadFeatureFlags(ctx)
}

/** SetManagerLogger 替换日志函数；传 nil 时保留默认 log.Printf，避免下游调用点空指针 by:Leftyer dt:2024-08-06 */
func SetManagerLogger(fn func(format string, args ...any)) {
	if fn == nil {
		Logger = log.Printf
		return
	}
	Logger = fn
}

/** CheckLatestVersion 走 PG 查 sys_dict（不是 sqlite）。 IsOnline=false 时直接短路，不触网。 'LASTESTVERSION' 少一个 T，但线上库就是这条记录，代码里不要改拼写。 by:Leftyer dt:2024-08-06 */
func CheckLatestVersion(ctx context.Context, currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	if !IsOnline {
		return ``, false, fmt.Errorf(`当前离线，无法检查更新`)
	}
	if kitrepository.PGDBManager == nil {
		return ``, false, fmt.Errorf(`未配置在线数据库，无法检查更新`)
	}
	if strings.TrimSpace(currentVersion) == `` {
		Logger(`[CheckLatestVersion] 当前版本号为空，无法比对`)
		return ``, false, fmt.Errorf(`当前版本号为空`)
	}
	sysDictRepo := kitrepository.SysDictRepo(kitrepository.PGDBManager)
	dto := kitrepository.SysDictDto{Dickey: `LASTESTVERSION`}

	config, err := sysDictRepo.GetSingle(ctx, dto)
	if err != nil {
		Logger(`[CheckLatestVersion] 配置查询失败: %v`, err)
		return ``, false, err
	}

	latestVersion = config.DicVal
	if latestVersion == `` {
		Logger(`[CheckLatestVersion] 线上版本配置为空`)
		return ``, false, fmt.Errorf(`线上版本配置为空`)
	}
	hasUpdate = kitutility.CompareVersion(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}
