/* morekit_manager.go 管理器运行时配置与系统/审批类型别名门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"log"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/*---------------  管理器与模型 ---------------*/
/*
 * 宿主侧门面：把应用启动流程接到 kitRepository 内部实现。
 * main/cmd 只允许导入这一层；仓储内部实现保持不导出。
 * by:Leftyer dt:2024-08-06
 */

/* SetDBManager 注入 sqlite 版 DBManager（单例接线） by:Leftyer dt:2024-08-06 */
func SetDBManager(db DBer) { kitrepository.SetDBManager(db) }

/* SetPGDBManager 注入 postgresql 版 DBManager（双数据库方言支持） by:Leftyer dt:2024-08-06 */
func SetPGDBManager(db DBer) { kitrepository.SetPGDBManager(db) }

/* SetCurrentUserInfo 写入全局登录上下文（存在 kitrepository），非租户隔离 by:Leftyer dt:2024-08-06 */
func SetCurrentUserInfo(u *SysUserQuery) { kitrepository.SetCurrentUserInfo(u) }

/* GetCurrentUserInfo 读取当前操作人快照（供 SysLog 审计与 EnrichInfo 使用） by:Leftyer dt:2024-08-06 */
func GetCurrentUserInfo() *SysUserQuery { return kitrepository.GetCurrentUserInfo() }

/* ColumnMeta 类型别名再导出，宿主无需直接导入 kitrepository by:Leftyer dt:2024-08-06 */
type ColumnMeta = kitrepository.ColumnMeta

/* SetCategoryColumnMap 注入分类表邻接表列定义，供 SysCategory 动态查询；与注册表共用写锁 by:Leftyer dt:2024-08-06 */
func SetCategoryColumnMap(m map[string][]ColumnMeta) { kitrepository.SetCategoryColumns(m) }

/*---------------  系统域类型导出 ---------------*/
/*
 * IAM 域类型的再导出面。
 * 全部是类型别名（=）而非新结构体，内存布局仍在 kitrepository。
 * by:Leftyer dt:2024-08-06
 */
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

/*---------------  审批域类型导出 ---------------*/
/*
 * 审批流类型的再导出面。
 * 由启动期 EnableApproval 开关控制；精简部署下相关表可能不存在。
 * by:Leftyer dt:2024-08-06
 */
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

/*---------------  运行时配置（由宿主启动时注入） ---------------*/
/*
 * 只在启动期赋值，运行期不是并发安全的。
 * by:Leftyer dt:2024-08-06
 */
var (
	CachePath      string
	Version        = "v1.0.0"
	IsOnline       = false
	EnableShare    = true
	EnableApproval = false
)

/* Logger 默认走标准库 log.Printf，可用 SetManagerLogger 替换 by:Leftyer dt:2024-08-06 */
var Logger = log.Printf

/* SetCachePath 设置缓存根目录，AppDataPath 据此解析 by:Leftyer dt:2024-08-06 */
func SetCachePath(p string) { CachePath = p }

/* SetVersion 设置应用版本号，CheckLatestVersion 会与 sys_dict 中的值比对 by:Leftyer dt:2024-08-06 */
func SetVersion(v string) { Version = v }

/* SetIsOnline 控制是否发起网络请求（含 CheckLatestVersion），离线模式直接返回 by:Leftyer dt:2024-08-06 */
func SetIsOnline(b bool) { IsOnline = b }

/* SetFeatureFlags 开关领域功能；审批关闭时不需要 BizApproval 相关表 by:Leftyer dt:2024-08-06 */
func SetFeatureFlags(share, approval bool) { EnableShare, EnableApproval = share, approval }

/* SetManagerLogger 替换日志函数；传 nil 时保留默认 log.Printf，避免下游调用点空指针 by:Leftyer dt:2024-08-06 */
func SetManagerLogger(fn func(format string, args ...any)) {
	if fn == nil {
		Logger = log.Printf
		return
	}
	Logger = fn
}

/*---------------  版本升级检查 ---------------*/

/*
 * CheckLatestVersion 走 PG 查 sys_dict（不是 sqlite）。
 * IsOnline=false 时直接短路，不触网。
 * 'LASTESTVERSION' 少一个 T，但线上库就是这条记录，代码里不要改拼写。
 * by:Leftyer dt:2024-08-06
 */
func CheckLatestVersion(ctx context.Context, currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	if !IsOnline {
		return "", false, fmt.Errorf("当前离线，无法检查更新")
	}
	if kitrepository.PGDBManager == nil {
		return "", false, fmt.Errorf("未配置在线数据库，无法检查更新")
	}
	/* 当前版本为空时 CompareVersion 恒为 -1，会误报“有更新”，必须先拦 */
	if strings.TrimSpace(currentVersion) == "" {
		Logger("[CheckLatestVersion] 当前版本号为空，无法比对")
		return "", false, fmt.Errorf("当前版本号为空")
	}
	sysDictRepo := kitrepository.SysDictRepo(kitrepository.PGDBManager)
	dto := kitrepository.SysDictDto{Dickey: "LASTESTVERSION"}

	config, err := sysDictRepo.GetSingle(ctx, dto)
	if err != nil {
		Logger("[CheckLatestVersion] 配置查询失败: %v", err)
		return "", false, err
	}

	latestVersion = config.DicVal
	if latestVersion == "" {
		Logger("[CheckLatestVersion] 线上版本配置为空")
		return "", false, fmt.Errorf("线上版本配置为空")
	}
	hasUpdate = kitutility.CompareVersion(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}
