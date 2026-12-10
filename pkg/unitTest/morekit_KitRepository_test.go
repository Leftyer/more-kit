/** morekit_KitRepository_test.go 九张系统表的内存 sqlite 增删改查夹具与通用种子函数 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** 仓储用例的固定主键取值，与 demo 数据保持同一套样例 by:Leftyer dt:2024-08-06 */
const (
	repoOperator   = `u001`
	repoAdmin      = `admin`
	repoUserRole   = `user`
	repoOrgCode    = `ORG01`
	repoActionCode = `ACT01`
	repoRoleCode   = `role1`
	repoBenchTable = `bench`
)

/** kitRepoSysSchema 九张系统表建表语句，列顺序与模型结构体一致 by:Leftyer dt:2024-08-06 */
const kitRepoSysSchema = `CREATE TABLE IF NOT EXISTS sys_dict (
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
`

/** execKitRepoSchema 按分号切分建表语句后逐条执行（Go1.21 strings.SplitSeq） by:Leftyer dt:2024-08-06 */
func execKitRepoSchema(db morekit.DBer, schema string) error {
	ctx := kitrepository.SystemContext(context.Background())
	for stmt := range strings.SplitSeq(schema, `;`) {
		stmt = strings.TrimSpace(stmt)
		if stmt == `` {
			continue
		}
		if _, err := db.Exec(ctx, stmt); err != nil {
			return fmt.Errorf(`create table fail: %w`, err)
		}
	}
	return nil
}

/** newKitRepoSysDB 建临时 sqlite 目录并初始化九张表，t.Cleanup 里关闭句柄 by:Leftyer dt:2024-08-06 */
func newKitRepoSysDB(t *testing.T) morekit.DBer {
	t.Helper()
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `kitrepo_sys`, ConnStr: t.TempDir()}
	db, err := morekit.DBCore(cfg)
	if err != nil {
		skipIfNoCGO(t, err)
		t.Fatalf(`DBCore init fail: %v`, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := execKitRepoSchema(db, kitRepoSysSchema); err != nil {
		t.Fatalf(`%v`, err)
	}
	return db
}

/** kitModelId 反射读取指针模型里的 BaseEntity.Id by:Leftyer dt:2024-08-06 */
func kitModelId(model any) string {
	rv := reflect.ValueOf(model)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return ``
	}
	if f := rv.Elem().FieldByName(`Id`); f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ``
}

/** kitSetDtoId 反射写入 DTO 的 BaseEntity.Id by:Leftyer dt:2024-08-06 */
func kitSetDtoId(dto any, id string) {
	rv := reflect.ValueOf(dto)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	if f := rv.Elem().FieldByName(`Id`); f.IsValid() && f.CanSet() && f.Kind() == reflect.String {
		f.SetString(id)
	}
}

/** kitSetDtoPage 反射写入 DTO 的 Page_Index 与 Page_Size by:Leftyer dt:2024-08-06 */
func kitSetDtoPage(dto any, index, size int) {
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

/** seedKitRepoCRUD 通用全流程增删改查 by:Leftyer dt:2024-08-06 */
func seedKitRepoCRUD[T any, DTO any](t *testing.T, repo morekit.IBaseRepository[T, DTO], newModel func() *T) (*T, *T) {
	t.Helper()
	ctx := kitrepository.SystemContext(context.Background())

	m1 := newModel()
	if err := repo.Add(ctx, m1); err != nil {
		t.Fatalf(`Add fail: %v`, err)
	}
	if kitModelId(m1) == `` {
		t.Fatalf(`Add 后 Id 不应为空`)
	}

	m2 := newModel()
	if err := repo.Add(ctx, m2); err != nil {
		t.Fatalf(`Add#2 fail: %v`, err)
	}

	var dto DTO
	if total, err := repo.GetCount(ctx, dto); err != nil || total != 2 {
		t.Fatalf(`GetCount=%d err=%v want 2`, total, err)
	}

	kitSetDtoId(&dto, kitModelId(m1))
	got, err := repo.GetSingle(ctx, dto)
	if err != nil || got == nil {
		t.Fatalf(`GetSingle fail: %v`, err)
	}

	var listDto DTO
	if list, err := repo.GetList(ctx, listDto); err != nil || len(list) != 2 {
		t.Fatalf(`GetList len=%d err=%v want 2`, len(list), err)
	}

	var pageDto DTO
	kitSetDtoPage(&pageDto, 1, 10)
	if page, err := repo.GetPage(ctx, pageDto); err != nil || page.Total != 2 || len(page.List) != 2 {
		t.Fatalf(`GetPage total=%d len=%d err=%v want 2/2`, page.Total, len(page.List), err)
	}

	if err := repo.Edit(ctx, got); err != nil {
		t.Fatalf(`Edit fail: %v`, err)
	}

	return got, m2
}

/** kitRepoCount 断言 GetCount 的精确结果 by:Leftyer dt:2024-08-06 */
func kitRepoCount[T any, DTO any](t *testing.T, repo morekit.IBaseRepository[T, DTO], dto DTO, want int64) {
	t.Helper()
	ctx := kitrepository.SystemContext(context.Background())
	n, err := repo.GetCount(ctx, dto)
	if err != nil {
		t.Fatalf(`GetCount err: %v`, err)
	}
	if n != want {
		t.Fatalf(`GetCount=%d want %d`, n, want)
	}
}

/** TestKitRepositorySysDict 校验 Dickey/DicValLike/DicTypeIn 三类过滤 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysDict(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysDict Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysDictRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysDict {
		seq++
		return &kitrepository.SysDict{Dickey: fmt.Sprintf(`DIC%02d`, seq), DicVal: fmt.Sprintf(`字典%d`, seq), DicType: 1, SortOrder: seq}
	})

	dto := kitrepository.SysDictDto{Dickey: `DIC01`}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysDictDto{DickeyIn: []string{`DIC01`, `DIC02`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoLike := kitrepository.SysDictDto{DickeyLike: `IC0`}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoValLike := kitrepository.SysDictDto{DicValLike: `字典`}
	kitRepoCount(t, repo, dtoValLike, 2)

	dtoType := kitrepository.SysDictDto{DicType: 1}
	kitRepoCount(t, repo, dtoType, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysDictDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysDictDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysDict End ==========`)
}

/** TestKitRepositorySysUser 校验 AccountLike/IsActive/AccountType 过滤 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysUser(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysUser Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysUserRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysUser {
		seq++
		return &kitrepository.SysUser{AccountNo: fmt.Sprintf(`u%03d`, seq), Phone: fmt.Sprintf(`138%08d`, seq), AccountPwd: `pwd`, IsActive: 1, AccountType: 2}
	})

	dto := kitrepository.SysUserDto{AccountNo: repoOperator}
	kitRepoCount(t, repo, dto, 1)

	dtoLike := kitrepository.SysUserDto{AccountLike: `u00`}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoActive := kitrepository.SysUserDto{IsActive: 1}
	kitRepoCount(t, repo, dtoActive, 2)

	dtoType := kitrepository.SysUserDto{AccountType: 2}
	kitRepoCount(t, repo, dtoType, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysUser End ==========`)
}

/** TestKitRepositorySysLog 校验 OperatorIn/LogTitleLike/LogLevel 过滤 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysLog(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysLog Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysLogRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysLog {
		seq++
		return &kitrepository.SysLog{LogTitle: `登录日志`, Operator: fmt.Sprintf(`u%03d`, seq), LogLevel: seq, LogType: 1}
	})

	dto := kitrepository.SysLogDto{Operator: repoOperator}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysLogDto{OperatorIn: []string{repoOperator, `u002`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoLike := kitrepository.SysLogDto{LogTitleLike: `登录`}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoLevel := kitrepository.SysLogDto{LogLevel: 1}
	kitRepoCount(t, repo, dtoLevel, 1)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysLogDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysLogDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysLog End ==========`)
}

/** TestKitRepositorySysRole 校验 RoleCodeIn/RoleNameLike，序号 1 为 admin、2 为 user by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysRole(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysRole Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysRoleRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysRole {
		seq++
		if seq == 1 {
			return &kitrepository.SysRole{RoleCode: repoAdmin, RoleName: `管理员`, SortOrder: 1}
		}
		return &kitrepository.SysRole{RoleCode: repoUserRole, RoleName: `普通用户`, SortOrder: 2}
	})

	dto := kitrepository.SysRoleDto{RoleCode: repoAdmin}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysRoleDto{RoleCodeIn: []string{repoAdmin, repoUserRole}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoNameLike := kitrepository.SysRoleDto{RoleNameLike: `管理`}
	kitRepoCount(t, repo, dtoNameLike, 1)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysRoleDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysRoleDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysRole End ==========`)
}

/** TestKitRepositorySysOrg 校验 OrgCodeIn/OrgNameLike/OrgLevel/ParentId 四个树维度 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysOrg(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysOrg Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysOrgRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysOrg {
		seq++
		if seq == 1 {
			return &kitrepository.SysOrg{OrgCode: repoOrgCode, OrgName: `研发部`, OrgLevel: 1, ParentId: `p0`, SortOrder: 1}
		}
		return &kitrepository.SysOrg{OrgCode: `ORG02`, OrgName: `市场部`, OrgLevel: 2, ParentId: `p0`, SortOrder: 2}
	})

	dto := kitrepository.SysOrgDto{OrgCode: repoOrgCode}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysOrgDto{OrgCodeIn: []string{repoOrgCode, `ORG02`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoNameLike := kitrepository.SysOrgDto{OrgNameLike: `研发`}
	kitRepoCount(t, repo, dtoNameLike, 1)

	dtoLevel := kitrepository.SysOrgDto{OrgLevel: 1}
	kitRepoCount(t, repo, dtoLevel, 1)

	dtoParent := kitrepository.SysOrgDto{ParentId: `p0`}
	kitRepoCount(t, repo, dtoParent, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysOrgDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysOrgDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysOrg End ==========`)
}

/** TestKitRepositorySysAction 校验 ActCodeIn/ActNameLike/ResourceType，此处不断言 BitFlag by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysAction(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysAction Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysActionRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysAction {
		seq++
		if seq == 1 {
			return &kitrepository.SysAction{ActCode: repoActionCode, ActName: `查看`, ResourceType: 1, BitFlag: 1, GroupType: 1, SortOrder: 1}
		}
		return &kitrepository.SysAction{ActCode: `ACT02`, ActName: `编辑`, ResourceType: 1, BitFlag: 2, GroupType: 1, SortOrder: 2}
	})

	dto := kitrepository.SysActionDto{ActCode: repoActionCode}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysActionDto{ActCodeIn: []string{repoActionCode, `ACT02`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoNameLike := kitrepository.SysActionDto{ActNameLike: `查`}
	kitRepoCount(t, repo, dtoNameLike, 1)

	dtoRes := kitrepository.SysActionDto{ResourceType: 1}
	kitRepoCount(t, repo, dtoRes, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysActionDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysActionDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysAction End ==========`)
}

/** TestKitRepositorySysRolePermis 校验 RoleIdIn/MenuId/DataScope 过滤 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysRolePermis(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysRolePermis Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysRolePermisRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysRolePermis {
		seq++
		return &kitrepository.SysRolePermis{RoleId: fmt.Sprintf(`role%d`, seq), MenuId: `menu1`, ResourceType: 1, ActionId: fmt.Sprintf(`act%d`, seq), DataScope: 1, Extensions: `{}`}
	})

	dto := kitrepository.SysRolePermisDto{RoleId: repoRoleCode}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysRolePermisDto{RoleIdIn: []string{repoRoleCode, `role2`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoMenu := kitrepository.SysRolePermisDto{MenuId: `menu1`}
	kitRepoCount(t, repo, dtoMenu, 2)

	dtoScope := kitrepository.SysRolePermisDto{DataScope: 1}
	kitRepoCount(t, repo, dtoScope, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysRolePermisDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysRolePermisDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysRolePermis End ==========`)
}

/** TestKitRepositorySysUserOrgRole 校验 UserIdIn/OrgIdIn 与 RoleId 精确匹配 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysUserOrgRole(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysUserOrgRole Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysUserOrgRoleRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysUserOrgRole {
		seq++
		return &kitrepository.SysUserOrgRole{UserId: fmt.Sprintf(`user%d`, seq), OrgId: `org1`, RoleId: repoRoleCode}
	})

	dto := kitrepository.SysUserOrgRoleDto{UserId: `user1`}
	kitRepoCount(t, repo, dto, 1)

	dtoIn := kitrepository.SysUserOrgRoleDto{UserIdIn: []string{`user1`, `user2`}}
	kitRepoCount(t, repo, dtoIn, 2)

	dtoOrg := kitrepository.SysUserOrgRoleDto{OrgIdIn: []string{`org1`}}
	kitRepoCount(t, repo, dtoOrg, 2)

	dtoRole := kitrepository.SysUserOrgRoleDto{RoleId: repoRoleCode}
	kitRepoCount(t, repo, dtoRole, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysUserOrgRoleDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysUserOrgRoleDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysUserOrgRole End ==========`)
}

/** TestKitRepositorySysCategory 校验 TitleLike/TagLike/TypeIn/Status/ParentId 过滤 by:Leftyer dt:2024-08-06 */
func TestKitRepositorySysCategory(t *testing.T) {
	fmt.Println(`========== TestKitRepositorySysCategory Begin ==========`)
	db := newKitRepoSysDB(t)
	repo := kitrepository.SysCategoryRepo(db)
	ctx := kitrepository.SystemContext(context.Background())

	seq := 0
	one, two := seedKitRepoCRUD(t, repo, func() *kitrepository.SysCategory {
		seq++
		return &kitrepository.SysCategory{Title: fmt.Sprintf(`分类%d`, seq), Tag: fmt.Sprintf(`tag%d`, seq), CategoryType: 1, CategoryStatus: 1, SortOrder: seq, ParentId: `p0`}
	})

	dtoLike := kitrepository.SysCategoryDto{TitleLike: `分类`}
	kitRepoCount(t, repo, dtoLike, 2)

	dtoTag := kitrepository.SysCategoryDto{TagLike: `tag`}
	kitRepoCount(t, repo, dtoTag, 2)

	dtoType := kitrepository.SysCategoryDto{CategoryType: 1}
	kitRepoCount(t, repo, dtoType, 2)

	dtoTypeIn := kitrepository.SysCategoryDto{CategoryTypeIn: []int{1}}
	kitRepoCount(t, repo, dtoTypeIn, 2)

	dtoStatus := kitrepository.SysCategoryDto{CategoryStatus: 1}
	kitRepoCount(t, repo, dtoStatus, 2)

	dtoParent := kitrepository.SysCategoryDto{ParentId: `p0`}
	kitRepoCount(t, repo, dtoParent, 2)

	_ = repo.Remove(ctx, two.Id)
	kitRepoCount(t, repo, kitrepository.SysCategoryDto{}, 1)
	_ = repo.BatchRemove(ctx, []string{one.Id})
	kitRepoCount(t, repo, kitrepository.SysCategoryDto{}, 0)
	fmt.Println(`========== TestKitRepositorySysCategory End ==========`)
}

/** BenchmarkKitRepositorySysDict 字典仓储基准测试 历史问题：DBCore 的错误被下划线丢弃（v1.1 遗留）；b.Loop() 需 Go1.24 工具链 by:Leftyer dt:2024-08-06 */
func BenchmarkKitRepositorySysDict(b *testing.B) {
	fmt.Println(`========== BenchmarkKitRepositorySysDict Begin ==========`)
	cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: `kitrepo_bench`, ConnStr: b.TempDir()}
	db, _ := morekit.DBCore(cfg)
	defer func() { _ = db.Close() }()
	ctx := kitrepository.SystemContext(context.Background())
	if err := execKitRepoSchema(db, kitRepoSysSchema); err != nil {
		b.Fatalf(`%v`, err)
	}
	repo := kitrepository.SysDictRepo(db)
	b.ResetTimer()
	for b.Loop() {
		m := &kitrepository.SysDict{Dickey: repoBenchTable, DicVal: `基准`, DicType: 1, SortOrder: 1}
		_ = repo.Add(ctx, m)
	}
	fmt.Println(`========== BenchmarkKitRepositorySysDict End ==========`)
}
