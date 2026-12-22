/** morekit_bootstrap.go 宿主启动装配：建库、首次种子、版本同步、RBAC 回填、运行时配置 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Leftyer/more-kit/internal/kitdb"
	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 宿主启动入参；空字段走包内默认值 by:Leftyer dt:2024-08-06 */
type BootstrapConfig struct {
	/** 公共库名，必填；填写 PublicDBName 即接入全生态单实例公共库 by:Leftyer dt:2024-08-06 */
	DBName string
	/** 私有业务库名；为空表示与公共库同库（单库宿主兼容口径） by:Leftyer dt:2026-12-16 */
	BizDBName string
	/** AppData 下的缓存子目录名，必填 by:Leftyer dt:2024-08-06 */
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
	/** 建公共库表并写种子；种子失败会阻断启动，nil 表示无公共表 by:Leftyer dt:2024-08-06 */
	InitData func(ctx context.Context, db DBer) error
	/** 建私有库表并写私有种子，只在私有库执行一次；nil 表示无私有表 by:Leftyer dt:2026-12-16 */
	InitBizData func(ctx context.Context, db DBer) error
	/** 数据库类型：空或 sqlite 走本机 AppData 目录；postgresql 走连接串 by:Leftyer dt:2026-12-16 */
	DBType string
	/** 公共库连接串，DBType=postgresql 时必填 by:Leftyer dt:2026-12-16 */
	PublicConnStr string
	/** 私有库连接串，DBType=postgresql 且私有库与公共库分开时填；留空即 PG 单库 by:Leftyer dt:2026-12-16 */
	BizConnStr string
}

/** 启动产物 by:Leftyer dt:2024-08-06 */
type BootstrapResult struct {
	/** 已打开的公共库连接（sys_* 与审批域） by:Leftyer dt:2024-08-06 */
	DB DBer
	/** 已打开的私有业务库连接；与公共库同库时与 DB 指向同一实例 by:Leftyer dt:2026-12-16 */
	BizDB DBer
	/** 缓存目录绝对路径 by:Leftyer dt:2024-08-06 */
	CachePath string
}

/** 公共库口径：全生态共用一份 sys_* 与审批表，路径与库名固定，禁止各宿主自定义 by:Leftyer dt:2026-12-16 */
const (
	PublicDBName       = `morePublic`
	PublicCacheDirName = `moreCache`
	/** 公共库 sqlite 加密口令：历史常量仅作迁移凭据，实际口令由机器主密钥派生（见 kitdb.resolveDBPassword） by:Leftyer dt:2026-12-20 */
	PublicDBPassword = LegacyGlobalId
)

/** 启动流程里的固定键名与快照表名 by:Leftyer dt:2024-08-06 */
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
	/** 双库判定：postgresql 以私有连接串是否单独给出为准；sqlite 以库名是否不同为准，
	  留空或同名都退化为单库宿主，保持旧口径可用 by:Leftyer dt:2026-12-16 */
	isPG := cfg.DBType == DBTypePostgreSQL
	dual := cfg.BizDBName != `` && cfg.BizDBName != cfg.DBName
	if isPG {
		dual = strings.TrimSpace(cfg.BizConnStr) != ``
	}
	productKey := cfg.DBName
	if dual {
		productKey = cfg.BizDBName
	}
	/** 公共库是单实例，初始化标记必须按产品分键，否则先启动的产品会把后来者的种子挡掉 by:Leftyer dt:2026-12-16 */
	if cfg.BootStateKey == `` {
		cfg.BootStateKey = bootStateKeyDefault + `_` + productKey
	}
	if cfg.RbacStateKey == `` {
		cfg.RbacStateKey = rbacStateKeyDefault + `_` + productKey
	}

	cachePath, err := AppDataPath(cfg.CacheDirName)
	if err != nil {
		return nil, fmt.Errorf(`获取缓存目录失败: %w`, err)
	}
	/** PG 的公共库在服务端，本机只留缓存目录，不再单独造公共库目录 by:Leftyer dt:2026-12-16 */
	publicPath := cachePath
	if dual && !isPG {
		if publicPath, err = AppDataPath(PublicCacheDirName); err != nil {
			return nil, fmt.Errorf(`获取公共库目录失败: %w`, err)
		}
	}
	db, err := openBootstrapDB(cfg, isPG, cfg.DBName, cfg.PublicConnStr, publicPath)
	if err != nil {
		return nil, fmt.Errorf(`打开数据库失败: %w`, err)
	}
	/** 启动期统一预算：远端库不可达时返回可提示的错误，不把窗口挂死 by:Leftyer dt:2026-12-20 */
	bootCtx, bootCancel := context.WithTimeout(context.Background(), bootstrapTimeout)
	defer bootCancel()
	var bizDB DBer
	ok := false
	defer func() {
		if !ok {
			_ = db.Close()
			if bizDB != nil {
				_ = bizDB.Close()
			}
		}
	}()
	if dual {
		if bizDB, err = openBootstrapDB(cfg, isPG, cfg.BizDBName, cfg.BizConnStr, cachePath); err != nil {
			return nil, fmt.Errorf(`打开业务库失败: %w`, err)
		}
		/** 旧单库把 sys_* 与业务表混放，首次接入公共库时先整表搬迁，搬不动只记日志不阻断启动；
		  PG 分支没有历史单库形态，跳过搬迁 by:Leftyer dt:2026-12-16 */
		if !isPG {
			if err := migratePublicTables(bootCtx, bizDB, db); err != nil {
				logBootstrap(cfg.Logger, `[DB][Bootstrap] 迁移公共表失败: %v`, err)
			}
		}
	}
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
	if bizDB != nil && cfg.InitBizData != nil {
		if _, err := SnapshotInitOnce(store, cfg.BootStateKey+bizStateSuffix, func() error {
			return cfg.InitBizData(context.Background(), bizDB)
		}); err != nil {
			return nil, fmt.Errorf(`初始化业务数据失败: %w`, err)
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
	/** 宿主自有表优先取私有库，单库宿主回落到公共库 by:Leftyer dt:2026-12-16 */
	SetBizDBManager(db)
	if bizDB != nil {
		SetBizDBManager(bizDB)
	}
	/** 在线校验走 postgresql 句柄：PG 模式下公共库即在线的服务端库 by:Leftyer dt:2026-12-16 */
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
		if bizDB != nil {
			if err := kitdb.Checkpoint(bootCtx, bizDB); err != nil {
				logBootstrap(cfg.Logger, `[DB][Bootstrap] 业务库 WAL 归并失败: %v`, err)
			}
		}
	}

	SetCachePath(cachePath)
	SetVersion(cfg.Version)
	SetIsOnline(cfg.IsOnline)
	SetFeatureFlags(cfg.EnableShare, cfg.EnableApproval)
	ok = true
	result := &BootstrapResult{DB: db, BizDB: db, CachePath: cachePath}
	if bizDB != nil {
		result.BizDB = bizDB
	}
	return result, nil
}

/** 私有库初始化标记后缀，与公共库标记同表不同键 by:Leftyer dt:2026-12-16 */
const bizStateSuffix = `_biz`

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

/** 公共库承载的表：账号、组织、角色、权限、菜单、操作位、字典、日志与审批链 by:Leftyer dt:2026-12-16 */
/** 系统动作表名：种子、同步、清理、重置多处引用，收敛成常量避免各处字面量漂移 by:Leftyer dt:2026-12-20 */
/** 系统表名常量：种子、补齐、同步、重置多处引用，收敛后避免字面量漂移 by:Leftyer dt:2026-12-20 */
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

/** 公共表清单：首次启动时从公共库补齐私有库缺失的表 by:Leftyer dt:2024-08-06 */
var publicTables = []string{tbSysUser, tbSysOrg, tbSysRole, tbSysRolePermis, tbSysAction, tbSysCategory, tbSysDict, tbSysLog, tbSysUserOrgRole, `biz_approval`, `biz_approval_flow`, `biz_approval_flow_node`, `biz_approval_task`, `biz_approval_record`}

/** 把旧单库里的公共表整表搬到公共库，目标表已有数据或源表缺失都跳过 by:Leftyer dt:2026-12-16 */
func migratePublicTables(ctx context.Context, src DBer, dst DBer) error {
	if src == nil || dst == nil || src == dst {
		return nil
	}
	for _, tbl := range publicTables {
		if err := copyMissingTable(ctx, src, dst, tbl); err != nil {
			return err
		}
	}
	return nil
}

/** 按两表列交集拷贝，目标非空或源表不存在直接返回 by:Leftyer dt:2026-12-16 */
func copyMissingTable(ctx context.Context, src DBer, dst DBer, tbl string) error {
	dstCols, err := dst.GetTableColumns(ctx, tbl)
	if err != nil {
		return fmt.Errorf(`读取目标表 %s 列失败: %w`, tbl, err)
	}
	if len(dstCols) == 0 {
		return nil
	}
	var count int
	if err := dst.QueryRow(ctx, `SELECT COUNT(*) FROM `+tbl).Scan(&count); err != nil {
		return fmt.Errorf(`统计目标表 %s 行数失败: %w`, tbl, err)
	}
	/** 目标表已有行即视为搬迁完成，因此任何中途失败都不能 return nil，否则该表永远只搬一半 by:Leftyer dt:2026-12-20 */
	if count > 0 {
		return nil
	}
	srcCols, err := src.GetTableColumns(ctx, tbl)
	if err != nil {
		return fmt.Errorf(`读取源表 %s 列失败: %w`, tbl, err)
	}
	if len(srcCols) == 0 {
		return nil
	}
	srcNames := make(map[string]bool, len(srcCols))
	for _, col := range srcCols {
		srcNames[strings.ToLower(col.Name)] = true
	}
	names := make([]string, 0, len(dstCols))
	for _, col := range dstCols {
		if srcNames[strings.ToLower(col.Name)] {
			names = append(names, col.Name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	rows, err := src.Query(ctx, `SELECT `+strings.Join(names, `,`)+` FROM `+tbl)
	if err != nil {
		return fmt.Errorf(`查询源表 %s 失败: %w`, tbl, err)
	}
	defer func() { _ = rows.Close() }()
	batch := make([][]any, 0, 256)
	for rows.Next() {
		values := make([]any, len(names))
		ptrs := make([]any, len(names))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return fmt.Errorf(`读取源表 %s 行失败: %w`, tbl, err)
		}
		batch = append(batch, values)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf(`遍历源表 %s 失败: %w`, tbl, err)
	}
	if len(batch) == 0 {
		return nil
	}
	sqlText := `INSERT INTO ` + tbl + ` (` + strings.Join(names, `,`) + `) VALUES (` + kitdb.Placeholders(len(names)) + `) ON CONFLICT(id) DO NOTHING`
	return kitdb.Transact(ctx, dst, func(tx kitdb.DBer) error {
		for _, values := range batch {
			if _, err := tx.Exec(ctx, sqlText, values...); err != nil {
				return fmt.Errorf(`写入目标表 %s 失败: %w`, tbl, err)
			}
		}
		return nil
	})
}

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

/** morekit_approval_switch.go 审批开关装载 by:Leftyer dt:2024-08-06 */

/** 读字典 dicval 判定审批是否开启 by:Leftyer dt:2024-08-06 */
func ApprovalFlagOn(ctx context.Context, db DBer) bool {
	if db == nil {
		return false
	}
	var value string
	if err := db.QueryRow(ctx, `SELECT dicval FROM sys_dict WHERE dickey = 'approval_enabled' AND isdeleted = 0`).Scan(&value); err != nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case `1`, `true`, `on`, `yes`:
		return true
	}
	return false
}

/** 开关注入 more-kit，开启时建表并执行附加种子，最后同步审批菜单 by:Leftyer dt:2024-08-06 */
func LoadApprovalSwitch(ctx context.Context, db DBer, seed ...func(context.Context, DBer) error) error {
	if db == nil {
		return errors.New(`数据库未初始化`)
	}
	enable := ApprovalFlagOn(ctx, db)
	/** 只切审批位，共享位沿用宿主启动时的设置，避免热重载把 enableShare 抹成 false by:Leftyer dt:2024-08-06 */
	SetFeatureFlags(EnableShare, enable)
	if enable {
		if err := DBInitBizSchema(ctx, db); err != nil {
			return fmt.Errorf(`初始化审批表失败: %w`, err)
		}
		for _, fn := range seed {
			if err := fn(ctx, db); err != nil {
				return err
			}
		}
	}
	if err := SyncApprovalMenus(ctx); err != nil {
		return fmt.Errorf(`同步审批菜单失败: %w`, err)
	}
	return nil
}

/** morekit_seed.go 宿主种子真源：系统表种子、审批菜单与模块重置 by:Leftyer dt:2024-08-06 */

/** 固定 ID：菜单树、角色、组织、操作位种子跨版本共享，前端与各宿主保持同一套 by:Leftyer dt:2024-08-06 */
const (
	MenuSettingID  = `01KZH09QT0EBW1E8H86GJ0EDX7`
	seedMenuUserID = `01a1e1f7-8608-74d1-9873-721e583808be`
	seedMenuRoleID = `01a1e1f7-8608-74d2-ac95-06c15673a253`
	seedMenuOrgID  = `01a1e1f7-8608-74d3-9c7c-38529c92ff77`
	seedMenuMenuID = `01a1e1f7-8608-74d4-a920-df043963c215`
	seedMenuActID  = `01a1e1f7-8608-74d5-9ce0-f89fd8df002b`
	seedMenuDictID = `01a1e1f7-8608-74d6-8c72-fb561571b688`
	seedMenuLogID  = `01a1e1f7-8608-74d7-8461-7d235ffe90e4`

	seedMenuApprovalID = `01a3c0d1-2200-7c33-9f44-5a6b7c8d9e01`
	seedMenuFlowID     = `01a3c0d1-2201-7c33-9f44-5a6b7c8d9e02`
	seedMenuTaskID     = `01a3c0d1-2202-7c33-9f44-5a6b7c8d9e03`
	seedMenuRecordID   = `01a3c0d1-2203-7c33-9f44-5a6b7c8d9e04`
	seedApprovalSwID   = `01a3c0d1-2204-7c33-9f44-5a6b7c8d9e05`
	seedProductNameID  = `01a3c0d1-2205-7c33-9f44-5a6b7c8d9e06`

	seedRoleSuperID = `01a02a90-9a3e-749c-b5df-437c88e915e0`
	seedRoleAdminID = `01a02a91-0650-7ec5-bf02-42ef6b367ff4`
	seedOrgRootID   = `01a02a90-1475-7d4a-b2df-a38ad964d945`
	seedUserRootID  = `01a02a82-bab2-713d-9fa6-bdd7fff23b14`
	seedUserAdminID = `01a02a83-2ca1-77b0-a8a8-f2c7d2cd03ba`
	seedMemberRoot  = `01a02a8b-6100-755a-bfee-79748517e765`
	seedMemberAdmin = `01a02a8a-dcab-7ef3-84a9-02b40d436efb`

	seedTime = `2024-08-06 10:00:00`
	/** 启动期整体超时 by:Leftyer dt:2026-12-20 */
	bootstrapTimeout = 60 * time.Second

	/** 统一口令 admin 的 bcrypt 摘要，与 README、.env.example 口径一致 by:Leftyer dt:2024-08-06 */
	seedPwdAdmin = `$2a$10$wpfBlj4xbSN6mtD/U8hHv.8U2st5D/yPMNWG3sNWFS.Fk5I.BF8Ae`
	/** 超管保留账号口令，仅内网可用 by:Leftyer dt:2024-08-06 */
	seedPwdRoot = `$2a$12$qm4aO58.FQJxT1bpB.ARFOF4wAM9BybA7qSmQOJ9tR3p1JCqQcjJa`
)

/** 宿主种子配置：产品名写字典，审批菜单按需落库 by:Leftyer dt:2024-08-06 */
type SeedConfig struct {
	ProductName   string
	ApprovalMenus bool
}

/** 操作位种子：码表、名称、位权与排序，ID 固定供权限矩阵引用 by:Leftyer dt:2024-08-06 */
type seedAction struct {
	id, code, name string
	bit, sortOrder int
}

/** 七个操作位，顺序即排序 by:Leftyer dt:2024-08-06 */
var seedActions = []seedAction{
	{`01a02a8c-473e-7156-8b0e-c5fbf05fae0d`, `VIEW`, `查看`, 1, 1},
	{`01a02a8c-b596-7fc5-9a85-2aa5698a6ac1`, `ADD`, `新增`, 2, 2},
	{`01a02a8d-228c-79e2-aee7-8317fd7c5a87`, `EDIT`, `编辑`, 4, 3},
	{`01a02a8d-7aac-7741-94db-1a9ca78e2f06`, `DELETE`, `删除`, 8, 4},
	{`01a02a8e-ac62-74c5-a8a1-942cc4f6231f`, `UPLOAD`, `上传`, 16, 5},
	{`01a02a8f-13db-720b-a896-dbb80e4a7593`, `DOWNLOAD`, `下载`, 32, 6},
	{`01a02a90-2ee4-7f61-96c7-0f1b2ad3c4d8`, `READALL`, `读取全量`, 64, 7},
}

/** 生成 sys_action 插入语句 by:Leftyer dt:2024-08-06 */
func seedActionSpecs() []string {
	specs := make([]string, 0, len(seedActions))
	for _, a := range seedActions {
		specs = append(specs, fmt.Sprintf(`INSERT INTO sys_action (id, ctime, utime, isdeleted, remark, actcode, actname, resourcetype, bitflag, grouptype, sortorder) VALUES ('%s', '%s', '%s', 0, '%s', '%s', '%s', 1, %d, 1, %d) ON CONFLICT(id) DO NOTHING;`, a.id, seedTime, seedTime, a.name, a.code, a.name, a.bit, a.sortOrder))
	}
	return specs
}

/** 管理员默认授权菜单，审批项随开关决定是否参与种子 by:Leftyer dt:2024-08-06 */
func seedPermisMenuIDs(approval bool) []string {
	setting := []string{MenuSettingID, seedMenuUserID, seedMenuRoleID, seedMenuOrgID, seedMenuMenuID, seedMenuActID, seedMenuDictID, seedMenuLogID}
	if !approval {
		return setting
	}
	return append(setting, seedMenuApprovalID, seedMenuFlowID, seedMenuTaskID, seedMenuRecordID)
}

/** 管理员角色默认授予全部按钮权限，超管按 rolecode 判定无需落库 by:Leftyer dt:2024-08-06 */
func seedPermisSpecs(approval bool) []string {
	menus := seedPermisMenuIDs(approval)
	specs := make([]string, 0, len(menus)*len(seedActions))
	for _, menuID := range menus {
		for _, a := range seedActions {
			specs = append(specs, fmt.Sprintf(`INSERT INTO sys_role_permis (id, ctime, utime, isdeleted, remark, roleid, menuid, resourcetype, actionid, datascope) VALUES ('seed-permis-%s-%s', '%s', '%s', 0, '管理员默认授权', '%s', '%s', 1, '%s', 0) ON CONFLICT(id) DO NOTHING;`, menuID, a.code, seedTime, seedTime, seedRoleAdminID, menuID, a.id))
		}
	}
	return specs
}

/** 菜单种子：标题、图标、前端路由标识、类型、排序与父级 by:Leftyer dt:2024-08-06 */
type seedMenu struct {
	id, title, icon, tag, parent string
	kind, sort                   int
}

/** 设置模块菜单，宿主共用 by:Leftyer dt:2024-08-06 */
var seedSettingMenus = []seedMenu{
	{MenuSettingID, `设置`, `SettingOutlined`, `moreSetting`, ``, 1, 99},
	{seedMenuUserID, `人员管理`, `UserOutlined`, `UserInfoView`, MenuSettingID, 4, 1},
	{seedMenuRoleID, `角色管理`, `TeamOutlined`, `RoleInfoView`, MenuSettingID, 4, 2},
	{seedMenuOrgID, `组织架构`, `ApartmentOutlined`, `OrgInfoView`, MenuSettingID, 4, 3},
	{seedMenuMenuID, `菜单管理`, `MenuOutlined`, `MenuInfoView`, MenuSettingID, 4, 4},
	{seedMenuActID, `权限管理`, `SafetyOutlined`, `ActionInfoView`, MenuSettingID, 4, 5},
	{seedMenuDictID, `数据字典`, `BookOutlined`, `DictInfoView`, MenuSettingID, 4, 6},
	{seedMenuLogID, `系统日志`, `FileTextOutlined`, `LogInfoView`, MenuSettingID, 4, 7},
}

/** 审批中心菜单，随 approval_enabled 开关落库 by:Leftyer dt:2024-08-06 */
var seedApprovalMenus = []seedMenu{
	{seedMenuApprovalID, `审批中心`, `AuditOutlined`, `moreApproval`, ``, 1, 98},
	{seedMenuFlowID, `审批链配置`, `PartitionOutlined`, `ApprovalFlowView`, seedMenuApprovalID, 4, 1},
	{seedMenuTaskID, `我的待办`, `CheckSquareOutlined`, `ApprovalTaskView`, seedMenuApprovalID, 4, 2},
	{seedMenuRecordID, `审批记录`, `HistoryOutlined`, `ApprovalRecordView`, seedMenuApprovalID, 4, 3},
}

/** 生成 sys_category 插入语句 by:Leftyer dt:2024-08-06 */
func seedMenuSpecs(menus []seedMenu) []string {
	specs := make([]string, 0, len(menus))
	for _, m := range menus {
		specs = append(specs, fmt.Sprintf(`INSERT INTO sys_category (id, ctime, utime, isdeleted, remark, title, icon, tag, categorytype, categorystatus, sortorder, parentid) VALUES ('%s', '%s', '%s', 0, '', '%s', '%s', '%s', %d, 1, %d, '%s') ON CONFLICT(id) DO NOTHING;`, m.id, seedTime, seedTime, m.title, m.icon, m.tag, m.kind, m.sort, m.parent))
	}
	return specs
}

/** 系统表种子，键为表名；ON CONFLICT 在 sqlite 与 postgresql 上语义一致 by:Leftyer dt:2024-08-06 */
func seedSpecs(conf SeedConfig) map[string][]string {
	dicts := []string{fmt.Sprintf(`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ('%s', '%s', '%s', 0, '审批功能开关：1 开启 0 关闭，改完即时生效', 'approval_enabled', '0', 1, 0) ON CONFLICT(id) DO NOTHING;`, seedApprovalSwID, seedTime, seedTime), fmt.Sprintf(`UPDATE sys_dict SET remark = '审批功能开关：1 开启 0 关闭，改完即时生效' WHERE id = '%s' AND remark <> '审批功能开关：1 开启 0 关闭，改完即时生效';`, seedApprovalSwID)}
	if name := strings.TrimSpace(conf.ProductName); name != `` {
		dicts = append(dicts, fmt.Sprintf(`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ('%s', '%s', '%s', 0, '产品名称，前端页头与标题取值', 'PRODUCTNAME', '%s', 1, 1) ON CONFLICT(id) DO NOTHING;`, seedProductNameID, seedTime, seedTime, name))
	}
	if conf.ApprovalMenus {
		return map[string][]string{
			tbSysUser:        seedUserSpecs(),
			tbSysRole:        seedRoleSpecs(),
			tbSysOrg:         seedOrgSpecs(),
			tbSysAction:      seedActionSpecs(),
			tbSysUserOrgRole: seedMemberSpecs(),
			tbSysRolePermis:  seedPermisSpecs(true),
			tbSysCategory:    append(seedMenuSpecs(seedSettingMenus), seedMenuSpecs(seedApprovalMenus)...),
			tbSysDict:        dicts,
		}
	}
	return map[string][]string{
		tbSysUser:        seedUserSpecs(),
		tbSysRole:        seedRoleSpecs(),
		tbSysOrg:         seedOrgSpecs(),
		tbSysAction:      seedActionSpecs(),
		tbSysUserOrgRole: seedMemberSpecs(),
		tbSysRolePermis:  seedPermisSpecs(false),
		tbSysCategory:    seedMenuSpecs(seedSettingMenus),
		tbSysDict:        dicts,
	}
}

/** 两个内置账号：超管 leftyer 与管理员 admin；sys_user.phone 为 NOT NULL UNIQUE，内置号用全 0 占位号（非真实号码），宿主绑定真实号码时覆盖 */
func seedUserSpecs() []string {
	return []string{
		fmt.Sprintf(`INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ('%s', '%s', '%s', 0, '超级管理员', 'leftyer', '00000000001', '%s', '', 1, 1, 'N0001') ON CONFLICT(id) DO NOTHING;`, seedUserRootID, seedTime, seedTime, seedPwdRoot),
		fmt.Sprintf(`INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ('%s', '%s', '%s', 0, '管理员', 'admin', '00000000002', '%s', '', 1, 2, 'N0002') ON CONFLICT(id) DO NOTHING;`, seedUserAdminID, seedTime, seedTime, seedPwdAdmin),
		fmt.Sprintf(`UPDATE sys_user SET phone = '00000000001' WHERE id = '%s' AND phone = '';`, seedUserRootID),
		fmt.Sprintf(`UPDATE sys_user SET phone = '00000000002' WHERE id = '%s' AND phone = '';`, seedUserAdminID),
	}
}

/** 两个内置角色：超管与管理员 by:Leftyer dt:2024-08-06 */
func seedRoleSpecs() []string {
	return []string{
		fmt.Sprintf(`INSERT INTO sys_role (id, ctime, utime, isdeleted, remark, rolecode, rolename, sortorder) VALUES ('%s', '%s', '%s', 0, '超级管理员', 'super_admin', '超级管理员', 0) ON CONFLICT(id) DO NOTHING;`, seedRoleSuperID, seedTime, seedTime),
		fmt.Sprintf(`INSERT INTO sys_role (id, ctime, utime, isdeleted, remark, rolecode, rolename, sortorder) VALUES ('%s', '%s', '%s', 0, '管理员', 'admin', '管理员', 1) ON CONFLICT(id) DO NOTHING;`, seedRoleAdminID, seedTime, seedTime),
	}
}

/** 根组织，其它组织由宿主任意扩展 by:Leftyer dt:2024-08-06 */
func seedOrgSpecs() []string {
	return []string{fmt.Sprintf(`INSERT INTO sys_org (id, ctime, utime, isdeleted, remark, orgcode, orgname, orglevel, parentid, sortorder) VALUES ('%s', '%s', '%s', 0, '系统管理组', 'ROOT', '系统管理组', 0, '', 0) ON CONFLICT(id) DO NOTHING;`, seedOrgRootID, seedTime, seedTime)}
}

/** 账号与组织角色的绑定 by:Leftyer dt:2024-08-06 */
func seedMemberSpecs() []string {
	return []string{
		fmt.Sprintf(`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES ('%s', '%s', '%s', 0, '超级管理员绑定', '%s', '%s', '%s') ON CONFLICT(id) DO NOTHING;`, seedMemberRoot, seedTime, seedTime, seedUserRootID, seedOrgRootID, seedRoleSuperID),
		fmt.Sprintf(`INSERT INTO sys_user_org_role (id, ctime, utime, isdeleted, remark, userid, orgid, roleid) VALUES ('%s', '%s', '%s', 0, '管理员绑定', '%s', '%s', '%s') ON CONFLICT(id) DO NOTHING;`, seedMemberAdmin, seedTime, seedTime, seedUserAdminID, seedOrgRootID, seedRoleAdminID),
	}
}

/** 种子落库顺序：被引用表先写、引用表后写，map 的随机序不能用来决定外键先后 by:Leftyer dt:2026-12-20 */
var seedTableOrder = []string{tbSysUser, tbSysRole, tbSysOrg, tbSysAction, tbSysUserOrgRole, tbSysRolePermis, tbSysCategory, tbSysDict}

/** 写宿主系统表种子：按固定表序逐表执行，失败即整体启动失败 by:Leftyer dt:2026-12-20 */
func SeedSysData(ctx context.Context, db DBer, conf SeedConfig) error {
	specs := seedSpecs(conf)
	for _, table := range seedTableOrder {
		sqls, ok := specs[table]
		if !ok {
			continue
		}
		if err := DBExecAll(ctx, db, `SeedSysData-`+table, sqls...); err != nil {
			return fmt.Errorf(`初始化 %s 表失败: %w`, table, err)
		}
		delete(specs, table)
	}
	rest := make([]string, 0, len(specs))
	for table := range specs {
		rest = append(rest, table)
	}
	sort.Strings(rest)
	for _, table := range rest {
		if err := DBExecAll(ctx, db, `SeedSysData-`+table, specs[table]...); err != nil {
			return fmt.Errorf(`初始化 %s 表失败: %w`, table, err)
		}
	}
	return nil
}

/** 导出系统表种子，宿主可与自有种子合并后自行落库 by:Leftyer dt:2024-08-06 */
func SeedSpecs(conf SeedConfig) map[string][]string { return seedSpecs(conf) }

/** 落库审批中心菜单，仅在审批开关打开时调用，可重复执行 by:Leftyer dt:2024-08-06 */
func SeedApprovalMenus(ctx context.Context, db DBer) error {
	return DBExecAll(ctx, db, `SeedApprovalMenus`, seedMenuSpecs(seedApprovalMenus)...)
}

/** 关闭态清理审批菜单与其角色授权，可重复执行 by:Leftyer dt:2024-08-06 */
func PruneApprovalMenus(ctx context.Context, db DBer) error {
	ids := make([]string, 0, len(seedApprovalMenus))
	for _, m := range seedApprovalMenus {
		ids = append(ids, `'`+m.id+`'`)
	}
	list := strings.Join(ids, `,`)
	return DBExecAll(ctx, db, `PruneApprovalMenus`,
		`DELETE FROM sys_role_permis WHERE menuid IN (`+list+`);`,
		`DELETE FROM sys_category WHERE id IN (`+list+`);`)
}

/** 按当前开关同步审批菜单：开启补齐菜单与授权、关闭清理残留，宿主只调这一处 by:Leftyer dt:2024-08-06 */
func SyncApprovalMenus(ctx context.Context) error {
	db := kitrepository.DBManager
	if db == nil {
		return fmt.Errorf(`数据库未初始化`)
	}
	if !ApprovalEnabled() {
		return PruneApprovalMenus(ctx, db)
	}
	if err := SeedApprovalMenus(ctx, db); err != nil {
		return err
	}
	if _, err := EnsureRoleMenuGrants(ctx); err != nil {
		return err
	}
	return nil
}

/** 模块重置映射，键名与设置页模块保持一致 by:Leftyer dt:2024-08-06 */
var seedResetTables = map[string][]string{
	`moreUser`:   {tbSysUser, tbSysUserOrgRole},
	`moreRole`:   {tbSysRole, tbSysRolePermis},
	`moreMenu`:   {tbSysCategory},
	`moreAction`: {tbSysAction},
	`moreOrg`:    {tbSysOrg},
	`moreLog`:    {tbSysLog},
	`moreDict`:   {tbSysDict},
}

/** 按模块清空并重建种子，可选传 SeedConfig 保留产品名等宿主差异 by:Leftyer dt:2024-08-06 */
func SeedModuleReset(ctx context.Context, db DBer, modules []string, conf ...SeedConfig) ([]string, error) {
	cfg := SeedConfig{}
	if len(conf) > 0 {
		cfg = conf[0]
	}
	return SeedModuleResetWith(ctx, db, modules, seedSpecs(cfg))
}

/** 用宿主合并后的种子表做模块重置，未知模块直接跳过；准入只在此处判定，宿主直调同样受限 by:Leftyer dt:2024-08-06 */
func SeedModuleResetWith(ctx context.Context, db DBer, modules []string, specs map[string][]string) ([]string, error) {
	/** 重置会清空用户、角色、权限与菜单，导出函数必须先过准入 by:Leftyer dt:2024-08-06 */
	if err := RequireRootOrSystem(ctx); err != nil {
		return nil, err
	}
	done := make([]string, 0, len(modules))
	for _, module := range modules {
		tables, known := seedResetTables[module]
		if !known {
			continue
		}
		if _, err := DBResetTables(ctx, db, tables, specs); err != nil {
			return done, fmt.Errorf(`初始化模块 %s 失败: %w`, module, err)
		}
		done = append(done, module)
	}
	return done, nil
}
