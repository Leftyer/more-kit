/** morekit_bootstrap.go 宿主启动装配：建库、首次种子、版本同步、RBAC 回填、运行时配置 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"strings"

	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 宿主启动入参；空字段走包内默认值 by:Leftyer dt:2024-08-06 */
type BootstrapConfig struct {
	/** 库名，必填；十八罗汉仓统一取 domains.ProductName，禁止各宿主自定义 by:Leftyer dt:2026-12-23 */
	DBName string
	/** AppData 下的缓存子目录名，必填 by:Leftyer dt:2026-12-23 */
	CacheDirName string
	/** sqlite 加密口令 by:Leftyer dt:2024-08-06 */
	DBPassword string
	/** 当前版本，每次启动写入 sys_dict by:Leftyer dt:2024-08-06 */
	Version string
	/** 在线开关，默认离线 by:Leftyer dt:2024-08-06 */
	IsOnline bool
	/** 共享功能开关；零值即关闭，需要共享时宿主必须显式置 true by:Leftyer dt:2024-08-06 */
	EnableShare bool
	/** 审批功能开关；关闭时宿主不需要审批域 5 张表 by:Leftyer dt:2024-08-06 */
	EnableApproval bool
	/** 统一日志出口，同时接管 kitdb/仓储/管理器三处 by:Leftyer dt:2024-08-06 */
	Logger func(format string, args ...any)
	/** 首次初始化标记键，默认 application_bootstrap by:Leftyer dt:2024-08-06 */
	BootStateKey string
	/** 菜单授权回填标记键，默认 rbac_menu_grant_v1 by:Leftyer dt:2024-08-06 */
	RbacStateKey string
	/** 建表并写种子；种子失败会阻断启动，nil 表示无表 by:Leftyer dt:2026-12-23 */
	InitData func(ctx context.Context, db DBer) error
	/** 数据库类型：空或 sqlite 走本机 AppData 目录；postgresql 走连接串 by:Leftyer dt:2026-12-23 */
	DBType string
	/** 连接串，DBType=postgresql 时必填 by:Leftyer dt:2026-12-23 */
	ConnStr string
	/** 产品名，非空时每次启动校正 sys_dict 的 PRODUCTNAME，旧库残留的历史名不会再顶掉页头 by:Leftyer dt:2026-12-25 */
	ProductName string
}

/** 启动产物 by:Leftyer dt:2026-12-23 */
type BootstrapResult struct {
	/** 已打开的数据库连接 by:Leftyer dt:2026-12-23 */
	DB DBer
	/** 缓存目录绝对路径 by:Leftyer dt:2026-12-23 */
	CachePath string
}

/** 启动流程里的固定键名与快照表名 by:Leftyer dt:2026-12-23 */
const (
	bootStateKeyDefault = `application_bootstrap`
	rbacStateKeyDefault = `rbac_menu_grant_v1`
	snapshotTableName   = `app_state`
)

/** 打开 sqlite、首次写种子、同步版本号、回填 RBAC 授权并注入运行时配置。 by:Leftyer dt:2024-08-06 */
func Bootstrap(cfg BootstrapConfig) (*BootstrapResult, error) {
	if cfg.DBName == `` {
		return nil, fmt.Errorf(`数据库名不能为空`)
	}
	if cfg.CacheDirName == `` {
		return nil, fmt.Errorf(`缓存目录名不能为空`)
	}
	if cfg.Logger != nil {
		DBSetLogger(cfg.Logger)
		SetManagerLogger(cfg.Logger)
		RepositorySetLogger(cfg.Logger)
	}
	/** 库类型与初始化标记：同一台机器多产品各管一份种子，标记按库名分键 by:Leftyer dt:2026-12-23 */
	isPG := cfg.DBType == DBTypePostgreSQL
	if cfg.BootStateKey == `` {
		cfg.BootStateKey = bootStateKeyDefault + `_` + cfg.DBName
	}
	if cfg.RbacStateKey == `` {
		cfg.RbacStateKey = rbacStateKeyDefault + `_` + cfg.DBName
	}

	cachePath, err := AppDataPath(cfg.CacheDirName)
	if err != nil {
		return nil, fmt.Errorf(`获取缓存目录失败: %w`, err)
	}
	db, err := openBootstrapDB(cfg, isPG, cfg.DBName, cfg.ConnStr, cachePath)
	if err != nil {
		return nil, fmt.Errorf(`打开数据库失败: %w`, err)
	}
	/** 启动期统一预算：远端库不可达时返回可提示的错误，不把窗口挂死 by:Leftyer dt:2026-12-20 */
	bootCtx, bootCancel := context.WithTimeout(context.Background(), bootstrapTimeout)
	defer bootCancel()
	ok := false
	defer func() {
		if !ok {
			_ = db.Close()
		}
	}()
	store, err := NewSQLiteSnapshotStore(db, snapshotTableName)
	if err != nil {
		return nil, fmt.Errorf(`打开快照表失败: %w`, err)
	}

	if cfg.InitData != nil {
		if _, err := SnapshotInitOnce(store, cfg.BootStateKey, func() error {
			return cfg.InitData(bootCtx, db)
		}); err != nil {
			return nil, fmt.Errorf(`初始化数据失败: %w`, err)
		}
	}
	if cfg.Version == `` {
		logBootstrap(cfg.Logger, `[DB][UpVersion] 未提供版本号，跳过版本同步`)
	} else if err := DBUpVersion(context.Background(), db, cfg.Version); err != nil {
		logBootstrap(cfg.Logger, `[DB][UpVersion] 同步版本号失败: %v`, err)
	}
	/** 产品名以代码为准：初始化只跑一次，旧库里残留的历史名必须每次启动校正，前端页头才不会一直显示旧名 by:Leftyer dt:2026-12-25 */
	if name := strings.TrimSpace(cfg.ProductName); name != `` {
		if err := SyncProductName(bootCtx, db, name); err != nil {
			logBootstrap(cfg.Logger, `[DB][SyncProductName] 校正产品名失败: %v`, err)
		}
	}

	/** 审批开关以 sys_dict 的 approval_enabled 为准：启动期读一次，运行期由字典写入触发重载 by:Leftyer dt:2024-08-06 */
	if value, found := dictFlag(db, approvalFlagKey); found {
		cfg.EnableApproval = value
	}
	if cfg.EnableApproval {
		if err := DBInitBizSchema(context.Background(), db); err != nil {
			return nil, fmt.Errorf(`初始化审批表失败: %w`, err)
		}
	}

	SetDBManager(db)
	/** 在线校验走 postgresql 句柄：PG 模式下本机库即在线的服务端库 by:Leftyer dt:2026-12-23 */
	if isPG {
		SetPGDBManager(db)
	}
	/** 开关打开后补齐审批中心菜单与默认授权：关闭态安装、后续开启也能补上 by:Leftyer dt:2024-08-06 */
	if cfg.EnableApproval {
		if err := SeedApprovalMenus(bootCtx, db); err != nil {
			return nil, fmt.Errorf(`初始化审批菜单失败: %w`, err)
		}
		if _, err := EnsureRoleMenuGrants(bootCtx); err != nil {
			return nil, fmt.Errorf(`回填菜单授权失败: %w`, err)
		}
	} else if err := PruneApprovalMenus(bootCtx, db); err != nil {
		return nil, fmt.Errorf(`清理审批菜单失败: %w`, err)
	}
	if _, err := SnapshotInitOnce(store, cfg.RbacStateKey, func() error {
		_, err := EnsureRoleMenuGrants(bootCtx)
		return err
	}); err != nil {
		logBootstrap(cfg.Logger, `[DB][Bootstrap] 回填角色菜单授权失败: %v`, err)
	}

	/** 归并数据：WAL 是 sqlite 专有动作，PG 由服务端托管 by:Leftyer dt:2024-08-06 */
	if !isPG {
		if err := kitdb.Checkpoint(bootCtx, db); err != nil {
			logBootstrap(cfg.Logger, `[DB][Bootstrap] WAL 归并失败: %v`, err)
		}
	}

	SetCachePath(cachePath)
	SetVersion(cfg.Version)
	SetIsOnline(cfg.IsOnline)
	SetFeatureFlags(cfg.EnableShare, cfg.EnableApproval)
	ok = true
	return &BootstrapResult{DB: db, CachePath: cachePath}, nil
}

/** 按类型开库：postgresql 走连接串，sqlite 走本机目录 + 库名 by:Leftyer dt:2026-12-16 */
func openBootstrapDB(cfg BootstrapConfig, isPG bool, name, connStr, dir string) (DBer, error) {
	if !isPG {
		return DBCore(DBConfig{DBType: DBTypeSQLite, DBName: name, ConnStr: dir, Password: cfg.DBPassword})
	}
	if strings.TrimSpace(connStr) == `` {
		return nil, fmt.Errorf(`postgresql 模式缺少连接串: %s`, name)
	}
	return DBCore(DBConfig{DBType: DBTypePostgreSQL, ConnStr: connStr, MaxOpenConn: 20, MaxIdleConn: 10})
}

/** 系统表名常量：种子、补齐、同步、重置多处引用，收敛后避免字面量漂移 by:Leftyer dt:2026-12-23 */
const (
	tbSysUser        = `sys_user`
	tbSysOrg         = `sys_org`
	tbSysRolePermis  = `sys_role_permis`
	tbSysRole        = `sys_role`
	tbSysAction      = `sys_action`
	tbSysCategory    = `sys_category`
	tbSysDict        = `sys_dict`
	tbSysLog         = `sys_log`
	tbSysUserOrgRole = `sys_user_org_role`
)

/** 审批开关的字典键，值 1/true/on/yes 视为开启 by:Leftyer dt:2024-08-06 */
const approvalFlagKey = `approval_enabled`

/** 读 sys_dict 布尔开关；未命中（无记录或查询失败）时沿用宿主入参 by:Leftyer dt:2024-08-06 */
func dictFlag(db DBer, key string) (bool, bool) {
	dict, err := kitrepository.SysDictRepo(db).GetSingle(context.Background(), kitrepository.SysDictDto{Dickey: key})
	if err != nil {
		return false, false
	}
	switch strings.ToLower(strings.TrimSpace(dict.DicVal)) {
	case `1`, `true`, `on`, `yes`:
		return true, true
	}
	return false, true
}

/** 宿主没注入 Logger 时静默，避免默认 log 把可忽略失败打到 stderr by:Leftyer dt:2024-08-06 */
func logBootstrap(fn func(format string, args ...any), format string, args ...any) {
	if fn != nil {
		fn(format, args...)
	}
}

/** 产品名字典同步：dickey=PRODUCTNAME 每次启动写回代码里的值，库表未建由调用方决定是否忽略 by:Leftyer dt:2026-12-25 */
func SyncProductName(ctx context.Context, db DBer, name string) error {
	esc := strings.ReplaceAll(strings.TrimSpace(name), `'`, `''`)
	return DBExecSQL(ctx, db, `SyncProductName`, fmt.Sprintf(`UPDATE sys_dict SET dicval = '%s' WHERE dickey = 'PRODUCTNAME' AND dicval <> '%s';`, esc, esc))
}
