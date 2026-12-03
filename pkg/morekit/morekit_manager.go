/* morekit_manager.go 管理器运行时配置与系统/审批类型别名门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"context"
	"fmt"
	"log"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/*---------------  Manager / Model Area ---------------*/
/*
 * Host-side Facade: bridges app bootstrap -> kitRepository internals.
 * This is the ONLY surface imported by main/cmd; repo internals stay unexported.
 * by:Leftyer dt:2026-10-14
 */

/* Inject sqlite-backed DBManager into the kitRepository package (singleton wiring) by:Leftyer dt:2026-10-14 */
func SetDBManager(db DBer) { kitrepository.SetDBManager(db) }

/* Inject postgresql-backed DBManager (dual-dialect support; see kitRepositoryState.go) by:Leftyer dt:2026-10-14 */
func SetPGDBManager(db DBer) { kitrepository.SetPGDBManager(db) }

/* SetCurrentUserInfo: set global login context (stored in kitrepository), not tenant-safe by:Leftyer dt:2026-10-14 */
func SetCurrentUserInfo(u *SysUserQuery) { kitrepository.SetCurrentUserInfo(u) }

/* GetCurrentUserInfo: read current operator snapshot (fed into SysLog audit trail + EnrichInfo) */
func GetCurrentUserInfo() *SysUserQuery { return kitrepository.GetCurrentUserInfo() }

/* ColumnMeta: type-alias re-export so host packages need not import kitRepository directly by:Leftyer dt:2026-10-14 */
type ColumnMeta = kitrepository.ColumnMeta

/* SetCategoryColumnMap: inject adjacency-list column defs for SysCategory dynamic queries; shares the registry write lock by:Leftyer dt:2026-12-03 */
func SetCategoryColumnMap(m map[string][]ColumnMeta) { kitrepository.SetCategoryColumns(m) }

/*---------------  Sys Domain Type Exports ---------------*/
/*
 * Re-export surface for IAM domain types.
 * All declarations are type aliases (=), not new structs; memory layout lives in kitrepository.
 * by:Leftyer dt:2026-10-14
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

/*---------------  BizApproval Domain Type Exports ---------------*/
/*
 * Re-export surface for approval workflow types.
 * Gated by EnableApproval=false at bootstrap; tables may be absent in lite deployments.
 * by:Leftyer dt:2026-10-14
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

/*---------------  Runtime Configuration (injected by host bootstrap) ---------------*/
/*
 * Mutate ONLY at startup. Not per-request safe.
 * by:Leftyer dt:2026-10-14
 */
var (
	CachePath      string
	Version        = "v1.0.0"
	IsOnline       = false
	EnableShare    = true
	EnableApproval = false
)

/* Default manager logger uses stdlib log.Printf. Overridden via SetManagerLogger. by:Leftyer dt:2026-10-14 */
var Logger = log.Printf

/* Set cache root directory consumed by AppDataPath resolution by:Leftyer dt:2026-10-14 */
func SetCachePath(p string) { CachePath = p }

/* Set application semver; compared against sys_dict value in CheckLatestVersion by:Leftyer dt:2026-10-14 */
func SetVersion(v string) { Version = v }

/* Gate network calls including CheckLatestVersion. Offline mode returns early. by:Leftyer dt:2026-10-14 */
func SetIsOnline(b bool) { IsOnline = b }

/* Toggle domain features. Approval=false means BizApproval tables are not required. by:Leftyer dt:2026-10-14 */
func SetFeatureFlags(share, approval bool) { EnableShare, EnableApproval = share, approval }

/* Swap the wire logger. Chinese business log strings are preserved as-is downstream. by:Leftyer dt:2026-10-14 */
func SetManagerLogger(fn func(format string, args ...any)) { Logger = fn }

/*---------------  Version Upgrade Check ---------------*/

/*
 * CheckLatestVersion queries sys_dict over PG (not sqlite).
 * IsOnline=false short-circuits without network access.
 * Spelling 'LASTESTVERSION' matches the live DB row (missing T); do not rename in code.
 * by:Leftyer dt:2026-10-14
 */
func CheckLatestVersion(ctx context.Context, currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	if !IsOnline {
		return "", false, fmt.Errorf("当前离线，无法检查更新")
	}
	if kitrepository.PGDBManager == nil {
		return "", false, fmt.Errorf("未配置在线数据库，无法检查更新")
	}
	sysDictRepo := kitrepository.SysDictRepo(kitrepository.PGDBManager)
	dto := kitrepository.SysDictDto{Dickey: "LASTESTVERSION"}

	config, err := sysDictRepo.GetSingle(ctx, dto)
	if err != nil {
		Logger("[CheckLatestVersion] 配置查询失败: %v", err)
		return "", false, err
	}

	latestVersion = config.DicVal
	hasUpdate = kitutility.CompareVersion(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}
