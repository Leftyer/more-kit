/** kitauthz.go RBAC 授权引擎：管理角色集合、权限字典缓存、授权项缓存与前置校验；pkg/morekit 只做同名转发 by:Leftyer dt:2026-12-22 */

package kitauthz

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 当前登录人的按钮级授权项：菜单 tag 配操作位 code，前端直接用于按钮显隐 by:Leftyer dt:2024-08-06 */
type PermisItem struct {
	MenuTag    string `json:"menuTag"`
	ActionCode string `json:"actionCode"`
}

/** 管理角色编码（super_admin / root / admin）唯一真源：管理角色判定与受保护角色判定共用同一份集合 by:Leftyer dt:2026-12-22 */
var AdminRoleCodes = map[string]struct{}{`super_admin`: {}, `root`: {}, `admin`: {}}

/** 精确匹配管理角色编码，供按库内原值取角色的路径使用，不做任何归一 by:Leftyer dt:2026-12-22 */
func IsAdminRole(roleCode string) bool {
	_, ok := AdminRoleCodes[roleCode]
	return ok
}

/** 宽松匹配受保护角色：去首尾空白并转小写后再比对，兼容历史数据里的脏编码 by:Leftyer dt:2026-12-22 */
func IsProtectedRole(roleCode string) bool {
	_, ok := AdminRoleCodes[strings.ToLower(strings.TrimSpace(roleCode))]
	return ok
}

/** 超管账号类型，与 buildSysUserWhere 的 IgnoreRoot 过滤口径保持一致 by:Leftyer dt:2024-08-06 */
const RootAccountType = 1

/** 判定保留账号 by:Leftyer dt:2024-08-06 */
func IsRootUser(accountType int, id string) bool {
	return accountType == RootAccountType || kitrepository.IgnoreRootsUser(id)
}

/** 门面注入的依赖：本包不反向依赖 pkg/morekit，避免包循环；Logger 缺省丢弃日志，RoleIDs 缺省视为无角色 by:Leftyer dt:2026-12-22 */
var (
	Logger  = func(format string, args ...any) {}
	RoleIDs = func(ctx context.Context) []string { return nil }
)

/** 判断角色编码是否属于管理角色（super_admin / admin / root），走 sqlite by:Leftyer dt:2024-08-06 */
func IsRootRoles(ctx context.Context, roleIds []string) bool {
	if len(roleIds) == 0 {
		return false
	}
	list, err := kitrepository.SysRoleRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRoleDto{IdIn: roleIds})
	if err != nil {
		Logger(`[isRoot] 查角色失败: %v`, err)
		return false
	}
	for _, r := range list {
		if IsAdminRole(r.RoleCode) {
			return true
		}
	}
	return false
}

/** 权限项缓存兜底有效期：授权写入会立刻把缓存清空，TTL 只负责回收长期不访问的键 by:Leftyer dt:2026-12-20 */
const PermisCacheTTL = 10 * time.Second

/** 权限项缓存：每个请求链里 requirePermis 常被连续调用多次，按账号缓存避免同一份授权反复查库 by:Leftyer dt:2026-12-20 */
var (
	permisCacheMu sync.RWMutex
	permisCache   = make(map[string]permisCacheEntry, 64)
	permisEpoch   atomic.Uint64
)

/** 单账号的授权项快照，纪元不一致即视为失效 by:Leftyer dt:2026-12-20 */
type permisCacheEntry struct {
	items  []PermisItem
	expire time.Time
	epoch  uint64
}

/** 授权写入成功后调用：清空全部缓存并推进纪元，避免读到旧授权 by:Leftyer dt:2026-12-20 */
func InvalidatePermisCache() {
	permisEpoch.Add(1)
	permisCacheMu.Lock()
	clear(permisCache)
	permisCacheMu.Unlock()
}

/** 带缓存的授权项读取：系统上下文与无身份调用不进缓存，避免污染真实账号 by:Leftyer dt:2026-12-20 */
func ItemsCached(ctx context.Context) ([]PermisItem, error) {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` || kitrepository.IsSystemContext(ctx) {
		return Items(ctx)
	}
	key, epoch := u.UserId(), permisEpoch.Load()
	permisCacheMu.RLock()
	entry, ok := permisCache[key]
	permisCacheMu.RUnlock()
	if ok && entry.epoch == epoch && time.Now().Before(entry.expire) {
		return entry.items, nil
	}
	items, err := Items(ctx)
	if err != nil {
		return nil, err
	}
	permisCacheMu.Lock()
	permisCache[key] = permisCacheEntry{items: items, expire: time.Now().Add(PermisCacheTTL), epoch: epoch}
	permisCacheMu.Unlock()
	return items, nil
}

/** 菜单与操作位字典的缓存时长：字典低频变更，写入口显式失效兜底 by:Leftyer dt:2024-08-06 */
const PermisDictTTL = 60 * time.Second

/** 字典快照：dbKey 区分库句柄，stamp 判过期，map 发布后只读 by:Leftyer dt:2024-08-06 */
type permisDictSnapshot struct {
	dbKey         string
	stamp         time.Time
	tagOf, codeOf map[string]string
}

var (
	permisDictMu   sync.Mutex
	permisDictSnap permisDictSnapshot
)

/** 菜单或操作位变更后调用，立即作废字典快照，避免 60s 内用旧 tag/code 判权限 by:Leftyer dt:2024-08-06 */
func InvalidatePermisDict() {
	permisDictMu.Lock()
	permisDictSnap = permisDictSnapshot{}
	permisDictMu.Unlock()
}

/** 读菜单与操作位字典：命中快照直接复用，否则回源两表并刷新 by:Leftyer dt:2024-08-06 */
func LoadPermisDict(ctx context.Context) (map[string]string, map[string]string, error) {
	dbKey := fmt.Sprintf(`%p`, kitrepository.DBManager.Raw())
	permisDictMu.Lock()
	if snap := permisDictSnap; snap.dbKey == dbKey && time.Since(snap.stamp) < PermisDictTTL {
		permisDictMu.Unlock()
		return snap.tagOf, snap.codeOf, nil
	}
	permisDictMu.Unlock()
	cats, err := kitrepository.SysCategoryRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysCategoryDto{})
	if err != nil {
		return nil, nil, err
	}
	acts, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysActionDto{})
	if err != nil {
		return nil, nil, err
	}
	tagOf, codeOf := make(map[string]string, len(cats)), make(map[string]string, len(acts))
	for _, c := range cats {
		if c.Tag != `` {
			tagOf[c.Id] = c.Tag
		}
	}
	for _, a := range acts {
		if a.ActCode != `` {
			codeOf[a.Id] = a.ActCode
		}
	}
	permisDictMu.Lock()
	permisDictSnap = permisDictSnapshot{dbKey: dbKey, stamp: time.Now(), tagOf: tagOf, codeOf: codeOf}
	permisDictMu.Unlock()
	return tagOf, codeOf, nil
}

/** 组装授权项全集：根角色按全部菜单×全部操作位展开，其余按角色授权表翻译成 tag|code by:Leftyer dt:2024-08-06 */
func Items(ctx context.Context) ([]PermisItem, error) {
	tagOf, codeOf, err := LoadPermisDict(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]PermisItem, 0, len(tagOf)*len(codeOf))
	roles := RoleIDs(ctx)
	/** 无角色即无授权：空了直接短路，避免 RoleIdIn 空条件退化成全表授权 by:Leftyer dt:2024-08-06 */
	if len(roles) == 0 {
		return nil, nil
	}
	if IsRootRoles(ctx, roles) {
		for _, tag := range tagOf {
			for _, code := range codeOf {
				items = append(items, PermisItem{MenuTag: tag, ActionCode: code})
			}
		}
		return items, nil
	}
	perms, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleIdIn: roles})
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		tag, ok := tagOf[p.MenuId]
		if !ok {
			continue
		}
		code, ok := codeOf[p.ActionId]
		if !ok {
			continue
		}
		if _, dup := seen[tag+`|`+code]; dup {
			continue
		}
		seen[tag+`|`+code] = struct{}{}
		items = append(items, PermisItem{MenuTag: tag, ActionCode: code})
	}
	return items, nil
}

/** 只读动作位编码：读接口统一按它判授权 by:Leftyer dt:2024-08-06 */
const ActCodeView = `VIEW`

/** 破坏性初始化操作的准入判定：系统调用或超级管理员放行，其余一律拒绝；denied 为普通账号被拒文案 by:Leftyer dt:2024-08-06 */
func RequireRootOrSystem(ctx context.Context, denied string) error {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		if kitrepository.IsSystemContext(ctx) {
			return nil
		}
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	if IsRootUser(u.AccountType, u.UserId()) {
		return nil
	}
	return errors.New(denied)
}

/** 授权项匹配：menuTag 为空表示不限菜单，走按账号缓存 by:Leftyer dt:2026-12-20 */
func PermisMatched(ctx context.Context, menuTag, actionCode string) (bool, error) {
	items, err := ItemsCached(ctx)
	if err != nil {
		return false, err
	}
	for _, it := range items {
		if it.ActionCode == actionCode && (menuTag == `` || it.MenuTag == menuTag) {
			return true, nil
		}
	}
	return false, nil
}

/** 写操作前置校验：无身份快照一律拒绝，仅系统调用标记放行；其余按 MenuTag|ActionCode 命中判定，root 角色靠权限全量而非此处 bypass by:Leftyer dt:2024-08-06 */
func RequirePermis(ctx context.Context, menuTag, actionCode string) error {
	u := kitrepository.CurrentUser(ctx)
	if u == nil || u.UserId() == `` {
		if kitrepository.IsSystemContext(ctx) {
			return nil
		}
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	ok, err := PermisMatched(ctx, menuTag, actionCode)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return errors.New(`当前账号没有该操作的授权`)
}

/** 只读判定：系统上下文直接放行，其余按 MenuTag|ActionCode 命中授权项 by:Leftyer dt:2024-08-06 */
func HasPermis(ctx context.Context, menuTag, actionCode string) bool {
	if kitrepository.IsSystemContext(ctx) {
		return true
	}
	ok, _ := PermisMatched(ctx, menuTag, actionCode)
	return ok
}

/** 读接口前置校验：命中直接返回 nil，否则返回与写接口同口径的拒绝文案 by:Leftyer dt:2024-08-06 */
func RequireReadPermis(ctx context.Context, menuTag string) error {
	if HasPermis(ctx, menuTag, ActCodeView) {
		return nil
	}
	if kitrepository.CurrentUser(ctx) == nil {
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	return errors.New(`当前账号没有该操作的授权`)
}

/** 资源域动作判定：不绑定具体菜单，任一菜单带该动作码即放行，系统上下文放行 by:Leftyer dt:2024-08-06 */
func RequireActionCode(ctx context.Context, actionCode string) error {
	if kitrepository.IsSystemContext(ctx) {
		return nil
	}
	if u := kitrepository.CurrentUser(ctx); u == nil || u.UserId() == `` {
		return errors.New(`未登录或会话已失效，请重新登录`)
	}
	ok, err := PermisMatched(ctx, ``, actionCode)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return errors.New(`当前账号没有该操作的授权`)
}
