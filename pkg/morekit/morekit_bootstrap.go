/** morekit_bootstrap.go 宿主启动装配：建库、首次种子、版本同步、RBAC 回填、运行时配置 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** BootstrapConfig 宿主启动入参；空字段走包内默认值 by:Leftyer dt:2024-08-06 */
type BootstrapConfig struct {
	/** DBName sqlite 库名，必填 by:Leftyer dt:2024-08-06 */
	DBName string
	/** CacheDirName AppData 下的缓存子目录名，必填 by:Leftyer dt:2024-08-06 */
	CacheDirName string
	/** DBPassword sqlite 加密口令 by:Leftyer dt:2024-08-06 */
	DBPassword string
	/** Version 当前版本，每次启动写入 sys_dict by:Leftyer dt:2024-08-06 */
	Version string
	/** IsOnline 在线开关，默认离线 by:Leftyer dt:2024-08-06 */
	IsOnline bool
	/** EnableShare 共享功能开关；零值即关闭，需要共享时宿主必须显式置 true by:Leftyer dt:2024-08-06 */
	EnableShare bool
	/** EnableApproval 审批功能开关；关闭时宿主不需要审批域 5 张表 by:Leftyer dt:2024-08-06 */
	EnableApproval bool
	/** Logger 统一日志出口，同时接管 kitdb/仓储/管理器三处 by:Leftyer dt:2024-08-06 */
	Logger func(format string, args ...any)
	/** BootStateKey 首次初始化标记键，默认 application_bootstrap by:Leftyer dt:2024-08-06 */
	BootStateKey string
	/** RbacStateKey 菜单授权回填标记键，默认 rbac_menu_grant_v1 by:Leftyer dt:2024-08-06 */
	RbacStateKey string
	/** InitData 建宿主自有表并写种子；种子失败会阻断启动，nil 表示无宿主表 by:Leftyer dt:2024-08-06 */
	InitData func(ctx context.Context, db DBer) error
}

/** BootstrapResult 启动产物 by:Leftyer dt:2024-08-06 */
type BootstrapResult struct {
	/** DB 已打开的 sqlite 连接 by:Leftyer dt:2024-08-06 */
	DB DBer
	/** CachePath 缓存目录绝对路径 by:Leftyer dt:2024-08-06 */
	CachePath string
}

/** 启动流程里的固定键名与快照表名 by:Leftyer dt:2024-08-06 */
const (
	bootStateKeyDefault = `application_bootstrap`
	rbacStateKeyDefault = `rbac_menu_grant_v1`
	snapshotTableName   = `app_state`
)

/** Bootstrap 打开 sqlite、首次写种子、同步版本号、回填 RBAC 授权并注入运行时配置。 by:Leftyer dt:2024-08-06 */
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
	if cfg.BootStateKey == `` {
		cfg.BootStateKey = bootStateKeyDefault
	}
	if cfg.RbacStateKey == `` {
		cfg.RbacStateKey = rbacStateKeyDefault
	}

	cachePath, err := AppDataPath(cfg.CacheDirName)
	if err != nil {
		return nil, fmt.Errorf(`获取缓存目录失败: %w`, err)
	}
	db, err := DBCore(DBConfig{DBType: `sqlite`, DBName: cfg.DBName, ConnStr: cachePath, Password: cfg.DBPassword})
	if err != nil {
		return nil, fmt.Errorf(`打开数据库失败: %w`, err)
	}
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
			return cfg.InitData(context.Background(), db)
		}); err != nil {
			return nil, fmt.Errorf(`初始化数据失败: %w`, err)
		}
	}
	if cfg.Version == `` {
		logBootstrap(cfg.Logger, `[DB][UpVersion] 未提供版本号，跳过版本同步`)
	} else if err := DBUpVersion(context.Background(), db, cfg.Version); err != nil {
		logBootstrap(cfg.Logger, `[DB][UpVersion] 同步版本号失败: %v`, err)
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
	/** 开关打开后补齐审批中心菜单与默认授权：关闭态安装、后续开启也能补上 by:Leftyer dt:2024-08-06 */
	if cfg.EnableApproval {
		if err := SeedApprovalMenus(context.Background(), db); err != nil {
			return nil, fmt.Errorf(`初始化审批菜单失败: %w`, err)
		}
		if _, err := EnsureRoleMenuGrants(context.Background()); err != nil {
			return nil, fmt.Errorf(`回填菜单授权失败: %w`, err)
		}
	} else if err := PruneApprovalMenus(context.Background(), db); err != nil {
		return nil, fmt.Errorf(`清理审批菜单失败: %w`, err)
	}
	if _, err := SnapshotInitOnce(store, cfg.RbacStateKey, func() error {
		_, err := EnsureRoleMenuGrants(context.Background())
		return err
	}); err != nil {
		logBootstrap(cfg.Logger, `[DB][Bootstrap] 回填角色菜单授权失败: %v`, err)
	}

	/** 归并数据 by:Leftyer dt:2024-08-06 */
	if err := kitdb.Checkpoint(context.Background(), db); err != nil {
		logBootstrap(cfg.Logger, `[DB][Bootstrap] WAL 归并失败: %v`, err)
	}

	SetCachePath(cachePath)
	SetVersion(cfg.Version)
	SetIsOnline(cfg.IsOnline)
	SetFeatureFlags(cfg.EnableShare, cfg.EnableApproval)
	ok = true
	return &BootstrapResult{DB: db, CachePath: cachePath}, nil
}

/** approvalFlagKey 审批开关的字典键，值 1/true/on/yes 视为开启 by:Leftyer dt:2024-08-06 */
const approvalFlagKey = `approval_enabled`

/** dictFlag 读 sys_dict 布尔开关；未命中（无记录或查询失败）时沿用宿主入参 by:Leftyer dt:2024-08-06 */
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

/** logBootstrap 宿主没注入 Logger 时静默，避免默认 log 把可忽略失败打到 stderr by:Leftyer dt:2024-08-06 */
func logBootstrap(fn func(format string, args ...any), format string, args ...any) {
	if fn != nil {
		fn(format, args...)
	}
}
