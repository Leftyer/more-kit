/** morekit_seed.go 宿主种子真源：系统表种子、审批菜单与模块重置 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Leftyer/more-kit/internal/kitrepository"
)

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
		/** 产品名唯一来源是代码里的 domains.ProductName：旧库残留的旧值按 dickey 纠正，前端页头才不会一直显示历史名 by:Leftyer dt:2026-12-25 */
		dicts = append(dicts, fmt.Sprintf(`UPDATE sys_dict SET dicval = '%s', utime = '%s' WHERE dickey = 'PRODUCTNAME' AND dicval <> '%s';`, name, seedTime, name))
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

/** 两个内置账号：超管 leftyer 与管理员 admin；sys_user.phone 为 NOT NULL UNIQUE，内置号用全 0 占位号（非真实号码），宿主绑定真实号码时覆盖 by:Leftyer dt:2026-12-23 */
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
	slices.Sort(rest)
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
