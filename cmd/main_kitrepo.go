/** main_kitrepo.go 仓储种子子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitutility"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitRepo: 所有 kitRepository 实例共用的通用 CRUD 方法 by:Leftyer dt:2024-08-06 */
type kitRepo[T any, D any] interface {
	Add(ctx context.Context, model *T) error
	Edit(ctx context.Context, model *T) error
	Remove(ctx context.Context, id string) error
	BatchRemove(ctx context.Context, ids []string) error
	GetSingle(ctx context.Context, dto D) (*T, error)
	GetList(ctx context.Context, dto D) ([]*T, error)
	GetCount(ctx context.Context, dto D) (int64, error)
	GetPage(ctx context.Context, dto D) (kitutility.PageResult[T], error)
}

/** kitRepoSchema: 仓库表的DDL；列顺序与SELECT *扫描时的结构匹配 by:Leftyer dt:2024-08-06 */
const (
	demoOperator = `u001`
	demoBizID    = `biz1`
)

const kitRepoSchema = `CREATE TABLE IF NOT EXISTS sys_dict (
id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  dickey TEXT, dicval TEXT, dictype INTEGER, sortorder INTEGER
);
CREATE TABLE IF NOT EXISTS sys_user (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  accountno TEXT, phone TEXT, accountpwd TEXT, avatar TEXT, isactive INTEGER, accounttype INTEGER, wkno TEXT
);
CREATE TABLE IF NOT EXISTS sys_log (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  logtitle TEXT, logdescription TEXT, operator TEXT, loglevel INTEGER, logtype INTEGER
);
CREATE TABLE IF NOT EXISTS sys_role (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  rolecode TEXT, rolename TEXT, sortorder INTEGER
);
CREATE TABLE IF NOT EXISTS sys_org (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  orgcode TEXT, orgname TEXT, orglevel INTEGER, parentid TEXT, sortorder INTEGER
);
CREATE TABLE IF NOT EXISTS sys_action (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  actcode TEXT, actname TEXT, resourcetype INTEGER, bitflag INTEGER, grouptype INTEGER, sortorder INTEGER
);
CREATE TABLE IF NOT EXISTS sys_role_permis (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  roleid TEXT, menuid TEXT, resourcetype INTEGER, actionid TEXT, datascope INTEGER, extensions TEXT
);
CREATE TABLE IF NOT EXISTS sys_user_org_role (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  userid TEXT, orgid TEXT, roleid TEXT
);
CREATE TABLE IF NOT EXISTS sys_category (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  title TEXT, icon TEXT, tag TEXT, categorytype INTEGER, categorystatus INTEGER, sortorder INTEGER, parentid TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_flow (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  flow_name TEXT, org_id TEXT, biz_type INTEGER, flow_type INTEGER, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_flow_node (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  flow_id TEXT, node_name TEXT, node_id TEXT, node_type INTEGER, sort_order INTEGER,
  approver_type INTEGER, org_ids TEXT, user_ids TEXT, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_record (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  biz_id TEXT, org_id TEXT, role_id TEXT, node_id TEXT, approver TEXT, approval_status INTEGER,
  approval_action INTEGER, approval_comment TEXT, delegate_to_id TEXT, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  biz_id TEXT, org_id TEXT, role_id TEXT, flow_id TEXT, current_node_id TEXT,
  approval_type INTEGER, approval_status INTEGER, biz_status INTEGER, biz_result_status INTEGER, operator TEXT
);
CREATE TABLE IF NOT EXISTS biz_approval_task (
  id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER, remark TEXT,
  approval_id TEXT, biz_id TEXT, org_id TEXT, role_id TEXT, node_id TEXT, approver TEXT,
  approval_status INTEGER, task_status INTEGER, task_done_time TEXT, operator TEXT
);
`

/** execKitRepoSchema: 按分号分割 DDL 并逐条执行语句 by:Leftyer dt:2024-08-06 */
func execKitRepoSchema(db morekit.DBer, schema string) error {
	ctx := context.Background()
	for stmt := range strings.SplitSeq(schema, `;`) {
		stmt = strings.TrimSpace(stmt)
		if stmt == `` {
			continue
		}
		if _, err := db.Exec(ctx, stmt); err != nil {
			return fmt.Errorf(`执行 kitrepo 建表语句 %s: %w`, strings.SplitN(stmt, "\n", 2)[0], err)
		}
	}
	return nil
}

/** Sub-command 调度器 by:Leftyer dt:2024-08-06 */
func kitRepoDemo(fs *flag.FlagSet) int {
	_ = fs.Parse(os.Args[2:])

	dir, err := os.MkdirTemp(``, `morekit_kitrepo`)
	if err != nil {
		fmt.Println(`temp dir err:`, err)
		return 1
	}
	defer func() { _ = os.RemoveAll(dir) }()

	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `kitrepo_demo`, ConnStr: dir}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		fmt.Println(`DBCore err:`, err)
		return 1
	}
	defer func() { _ = db.Close() }()

	if err := execKitRepoSchema(db, kitRepoSchema); err != nil {
		fmt.Println(`create table err:`, err)
		return 1
	}

	userSeq := 0
	demoKitRepo(`SysDict`, kitrepository.SysDictRepo(db), func() *kitrepository.SysDict {
		return &kitrepository.SysDict{Dickey: `PRODUCT_NAME`, DicVal: `MorePro`, DicType: 1, SortOrder: 1}
	})
	demoKitRepo(`SysUser`, kitrepository.SysUserRepo(db), func() *kitrepository.SysUser {
		userSeq++
		return &kitrepository.SysUser{AccountNo: fmt.Sprintf(`u%03d`, userSeq), Phone: fmt.Sprintf(`138%08d`, userSeq), AccountPwd: `hash`, IsActive: 1, AccountType: 2}
	})
	demoKitRepo(`SysLog`, kitrepository.SysLogRepo(db), func() *kitrepository.SysLog {
		return &kitrepository.SysLog{LogTitle: `登录`, Operator: demoOperator, LogLevel: 1, LogType: 1}
	})
	demoKitRepo(`SysRole`, kitrepository.SysRoleRepo(db), func() *kitrepository.SysRole {
		return &kitrepository.SysRole{RoleCode: `admin`, RoleName: `管理员`, SortOrder: 1}
	})
	demoKitRepo(`SysOrg`, kitrepository.SysOrgRepo(db), func() *kitrepository.SysOrg {
		return &kitrepository.SysOrg{OrgCode: `root`, OrgName: `总部`, OrgLevel: 1, SortOrder: 1}
	})
	demoKitRepo(`SysAction`, kitrepository.SysActionRepo(db), func() *kitrepository.SysAction {
		return &kitrepository.SysAction{ActCode: `sys:add`, ActName: `新增`, ResourceType: 1, GroupType: 1, SortOrder: 1}
	})
	demoKitRepo(`SysRolePermis`, kitrepository.SysRolePermisRepo(db), func() *kitrepository.SysRolePermis {
		return &kitrepository.SysRolePermis{RoleId: `r1`, ActionId: `a1`, ResourceType: 1, DataScope: 1}
	})
	demoKitRepo(`SysUserOrgRole`, kitrepository.SysUserOrgRoleRepo(db), func() *kitrepository.SysUserOrgRole {
		return &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: `o1`, RoleId: `r1`}
	})
	demoKitRepo(`SysCategory`, kitrepository.SysCategoryRepo(db), func() *kitrepository.SysCategory {
		return &kitrepository.SysCategory{Title: `菜单`, Icon: `fa`, Tag: `menu`, CategoryType: 1, CategoryStatus: 1, SortOrder: 1}
	})
	demoKitRepo(`BizApprovalFlow`, kitrepository.BizApprovalFlowRepo(db), func() *kitrepository.BizApprovalFlow {
		return &kitrepository.BizApprovalFlow{FlowName: `通用审批流`, OrgId: `o1`, BizType: 1, FlowType: 1, Operator: demoOperator}
	})
	demoKitRepo(`BizApprovalFlowNode`, kitrepository.BizApprovalFlowNodeRepo(db), func() *kitrepository.BizApprovalFlowNode {
		return &kitrepository.BizApprovalFlowNode{FlowId: `f1`, NodeName: `审批节点`, NodeId: `n1`, NodeType: 1, SortOrder: 1, Operator: demoOperator}
	})
	demoKitRepo(`BizApproval`, kitrepository.BizApprovalRepo(db), func() *kitrepository.BizApproval {
		return &kitrepository.BizApproval{BizId: demoBizID, OrgId: `o1`, FlowId: `f1`, ApprovalType: 1, ApprovalStatus: 1, Operator: demoOperator}
	})
	demoKitRepo(`BizApprovalRecord`, kitrepository.BizApprovalRecordRepo(db), func() *kitrepository.BizApprovalRecord {
		return &kitrepository.BizApprovalRecord{BizId: demoBizID, OrgId: `o1`, NodeId: `n1`, Approvaler: demoOperator, ApprovalStatus: 1, ApprovalAction: 1, Operator: demoOperator}
	})
	demoKitRepo(`BizApprovalTask`, kitrepository.BizApprovalTaskRepo(db), func() *kitrepository.BizApprovalTask {
		return &kitrepository.BizApprovalTask{ApprovalId: `ap1`, BizId: demoBizID, NodeId: `n1`, Approvaler: demoOperator, ApprovalStatus: 1, TaskStatus: 1, Operator: demoOperator}
	})

	fmt.Println(`kitrepo demo finished.`)

	return 0
}

/** runKitRepo 只负责把 demo 退出码交给进程 by:Leftyer dt:2024-08-06 */
func runKitRepo(fs *flag.FlagSet) {
	os.Exit(kitRepoDemo(fs))
}

/** demoKitRepo: 运行单个仓库实例的完整 CRUD 生命周期 by:Leftyer dt:2024-08-06 */
func demoKitRepo[T any, D any](label string, repo kitRepo[T, D], factory func() *T) {
	ctx := context.Background()

	m1 := factory()
	if err := repo.Add(ctx, m1); err != nil {
		fmt.Println(`[`+label, `] Add err:`, err)
		return
	}
	fmt.Println(`[`+label, `] Add ok id=`+modelId(m1))

	m2 := factory()
	if err := repo.Add(ctx, m2); err != nil {
		fmt.Println(`[`+label, `] Add#2 err:`, err)
		return
	}
	fmt.Println(`[`+label, `] Add#2 ok id=`+modelId(m2))

	var dto D
	if total, err := repo.GetCount(ctx, dto); err != nil {
		fmt.Println(`[`+label, `] GetCount err:`, err)
		return
	} else {
		fmt.Println(`[`+label, `] GetCount=`+strconv.Itoa(int(total)))
	}

	setDtoId(&dto, modelId(m1))
	one, err := repo.GetSingle(ctx, dto)
	if err != nil {
		fmt.Println(`[`+label, `] GetSingle err:`, err)
		return
	}
	fmt.Println(`[`+label, `] GetSingle ok id=`+modelId(one))

	var listDto D
	if list, err := repo.GetList(ctx, listDto); err != nil {
		fmt.Println(`[`+label, `] GetList err:`, err)
		return
	} else {
		fmt.Println(`[`+label, `] GetList count=`+strconv.Itoa(int(len(list))))
	}

	var pageDto D
	setDtoPage(&pageDto, 1, 10)
	if page, err := repo.GetPage(ctx, pageDto); err != nil {
		fmt.Println(`[`+label, `] GetPage err:`, err)
		return
	} else {
		fmt.Println(`[`+label, `] GetPage total=`+strconv.Itoa(int(page.Total)), `list=`+strconv.Itoa(int(len(page.List))))
	}

	if err := repo.Edit(ctx, one); err != nil {
		fmt.Println(`[`+label, `] Edit err:`, err)
		return
	}
	fmt.Println(`[`+label, `] Edit ok id=`+modelId(one))

	if err := repo.Remove(ctx, modelId(m2)); err != nil {
		fmt.Println(`[`+label, `] Remove err:`, err)
		return
	}
	fmt.Println(`[`+label, `] Remove ok id=`+modelId(m2))

	if err := repo.BatchRemove(ctx, []string{modelId(m1)}); err != nil {
		fmt.Println(`[`+label, `] BatchRemove err:`, err)
		return
	}
	fmt.Println(`[`+label, `] BatchRemove ok id=`+modelId(m1))
}

/** modelId: 从模型指针中获取 BaseEntity.Id by:Leftyer dt:2024-08-06 */
func modelId(model any) string {
	rv := reflect.ValueOf(model)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return ``
	}
	if f := rv.Elem().FieldByName(`Id`); f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ``
}

/** setDtoId: reflect-set BaseEntity.Id 对于 DTO 指针 by:Leftyer dt:2024-08-06 */
func setDtoId(dto any, id string) {
	rv := reflect.ValueOf(dto)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	if f := rv.Elem().FieldByName(`Id`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(id)
	}
}

/** setDtoPage: 在 DTO 指针上反映分页字段（Page_Index / Page_Size） by:Leftyer dt:2024-08-06 */
func setDtoPage(dto any, index, size int) {
	rv := reflect.ValueOf(dto)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	e := rv.Elem()
	if f := e.FieldByName(`Page_Index`); f.IsValid() && f.CanSet() {
		f.SetInt(int64(index))
	}
	if f := e.FieldByName(`Page_Size`); f.IsValid() && f.CanSet() {
		f.SetInt(int64(size))
	}
}
