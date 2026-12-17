/** kitrepository_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitschema"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** repoBadBase 缺 Id 的非标准基础字段，模拟宿主实体写错字段名 by:Leftyer dt:2024-08-06 */
type repoBadBase struct {
	CTime     string `db:"ctime"`
	UTime     string `db:"utime"`
	IsDeleted int    `db:"isdeleted"`
}

/** repoBadEntity 内嵌了名为 BaseEntity 但字段不全的实体 by:Leftyer dt:2024-08-06 */
type repoBadEntity struct {
	BaseEntity repoBadBase
	Name       string `db:"name"`
}

/** TestKitRepositoryAddRejectsIncompleteBase 缺 Id 的实体在新增时必须返回 ErrEntityBase，不能反射 panic by:Leftyer dt:2024-08-06 */
func TestKitRepositoryAddRejectsIncompleteBase(t *testing.T) {
	repo := kitrepository.BaseRepo[repoBadEntity](nil, `t_bad`, func(struct{}, *strings.Builder) ([]any, error) { return nil, nil })
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf(`缺 Id 的实体应返回错误而非 panic: %v`, r)
		}
	}()
	if err := repo.Add(kitrepository.SystemContext(context.Background()), &repoBadEntity{}); !errors.Is(err, kitrepository.ErrEntityBase) {
		t.Fatalf(`应返回 ErrEntityBase，实际 %v`, err)
	}
}

/** repoOrderRow 排序测试实体 by:Leftyer dt:2024-08-06 */
type repoOrderRow struct {
	Id        string `db:"id"`
	CTime     string `db:"ctime"`
	SortOrder int    `db:"sortorder"`
	IsDeleted int    `db:"isdeleted"`
}

/** repoOrderDto 排序与分页参数载体，字段名即反射约定 by:Leftyer dt:2024-08-06 */
type repoOrderDto struct {
	Id, SortField, SortType string
	IdIn                    []string
	BeginCTime, EndCTime    string
	Page_Index, Page_Size   int
}

/** TestKitRepositoryOrderBy 默认倒序、显式升序、多列，以及注入一律退回默认 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryOrderBy(t *testing.T) {
	db := useTempDB(t, `orderby`, `CREATE TABLE t_order (id TEXT PRIMARY KEY, ctime TEXT NOT NULL, sortorder INTEGER NOT NULL, isdeleted INTEGER NOT NULL DEFAULT 0);`)
	ctx := kitrepository.SystemContext(context.Background())
	for _, row := range [][3]any{{`r1`, `2024-08-06 00:00:01`, 1}, {`r2`, `2024-08-06 00:00:02`, 2}, {`r3`, `2024-08-06 00:00:03`, 3}} {
		if _, err := db.Exec(ctx, `INSERT INTO t_order (id, ctime, sortorder, isdeleted) VALUES ($1, $2, $3, 0)`, row[0], row[1], row[2]); err != nil {
			t.Fatalf(`插入失败: %v`, err)
		}
	}
	repo := kitrepository.BaseRepo[repoOrderRow](db, `t_order`, func(d repoOrderDto, sb *strings.Builder) ([]any, error) {
		return kitrepository.BuildWhere(d.Id, d.IdIn, d.BeginCTime, d.EndCTime, sb), nil
	})
	ids := func(dto repoOrderDto) string {
		list, err := repo.GetList(ctx, dto)
		if err != nil {
			t.Fatalf(`查询失败: %v`, err)
		}
		out := make([]string, len(list))
		for i, row := range list {
			out[i] = row.Id
		}
		return strings.Join(out, `,`)
	}
	for _, c := range []struct {
		name string
		dto  repoOrderDto
		want string
	}{
		{`默认按 ctime 倒序`, repoOrderDto{}, `r3,r2,r1`},
		{`单列升序`, repoOrderDto{SortField: `sortorder`, SortType: `asc`}, `r1,r2,r3`},
		{`字段带空格`, repoOrderDto{SortField: ` sortorder `}, `r3,r2,r1`},
		{`多列升序`, repoOrderDto{SortField: `sortorder,ctime`, SortType: `asc`}, `r1,r2,r3`},
		{`分号注入退回默认`, repoOrderDto{SortField: `id;drop table t_order`}, `r3,r2,r1`},
		{`恒真片段退回默认`, repoOrderDto{SortField: `sortorder,1=1`}, `r3,r2,r1`},
		{`尾逗号退回默认`, repoOrderDto{SortField: `sortorder,`}, `r3,r2,r1`},
	} {
		if got := ids(c.dto); got != c.want {
			t.Fatalf(`%s: got %q want %q`, c.name, got, c.want)
		}
	}
}

/** useTempDB 建临时库并注入为全局句柄，测试结束还原 by:Leftyer dt:2024-08-06 */
func useTempDB(t *testing.T, name string, ddl ...string) kitdb.DBer {
	t.Helper()
	db := openTempDB(t, name, 0)
	previous := kitrepository.DBManager
	kitrepository.SetDBManager(db)
	t.Cleanup(func() { kitrepository.SetDBManager(previous) })
	for _, stmt := range ddl {
		if err := kitdb.ExecSQL(kitrepository.SystemContext(context.Background()), db, `test`, stmt); err != nil {
			t.Fatalf(`建表失败: %v`, err)
		}
	}
	return db
}

/** TestKitRepositoryRejectsIllegalKeywordColumn 列定义里的非法列名不能拼进 SQL，更不能变成恒真条件 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryRejectsIllegalKeywordColumn(t *testing.T) {
	db := useTempDB(t, `catrobust`, `CREATE TABLE cat_a (id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER DEFAULT 0,remark TEXT, workspace TEXT, name TEXT);`)
	ctx := kitrepository.SystemContext(context.Background())
	if _, err := db.Exec(ctx, `INSERT INTO cat_a (id, ctime, utime, isdeleted, workspace, name) VALUES ($1, $2, $3, 0, '', 'abc')`, `r1`, `2024-08-06 10:00:00`, `2024-08-06 10:00:00`); err != nil {
		t.Fatalf(`插入测试数据失败: %v`, err)
	}
	previous := kitrepository.CategoryColumns(`cat_a`)
	kitrepository.SetCategoryColumns(map[string][]kitrepository.ColumnMeta{
		`cat_a`: {{Key: `name`, Type: `string`}, {Key: `name) OR 1=1 --`, Type: `string`}},
	})
	t.Cleanup(func() { kitrepository.SetCategoryColumns(map[string][]kitrepository.ColumnMeta{`cat_a`: previous}) })
	if hit := kitrepository.GetCategoryDataList(ctx, `cat_a`, 1, 10, `abc`, ``); hit.Code != 1 {
		t.Fatalf(`关键字检索失败: %s`, hit.Message)
	}
	miss := kitrepository.GetCategoryDataList(ctx, `cat_a`, 1, 10, `不存在的关键字`, ``)
	if miss.Code != 1 {
		t.Fatalf(`未命中检索失败: %s`, miss.Message)
	}
	if total, _ := miss.Data.(map[string]any)[`total`].(int64); total != 0 {
		t.Fatalf(`非法列名被拼进 SQL，未命中却返回 %d 行`, total)
	}
}

/** TestKitRepositoryEnrichKeepsPartial 组织/角色表缺失时，用户信息仍要补上，不能整体放弃 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryEnrichKeepsPartial(t *testing.T) {
	db := useTempDB(t, `enrichrobust`, kitschema.SQLForTable(`sys_user`)...)
	ctx := kitrepository.SystemContext(context.Background())
	if _, err := db.Exec(ctx, `INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ($1, $2, $3, 0, '', $4, $5, $6, '', 1, 3, '')`, `u1`, `2024-08-06 10:00:00`, `2024-08-06 10:00:00`, `leftyer`, `13800000000`, `hash`); err != nil {
		t.Fatalf(`插入用户失败: %v`, err)
	}
	list := []*kitrepository.SysUserOrgRoleDto{{UserId: `u1`, OrgId: `o1`, RoleId: `ro1`}}
	kitrepository.SysUserOrgRoleEnrichInfo(ctx, list)
	if list[0].UserInfo.AccountNo != `leftyer` {
		t.Fatalf(`组织/角色查询失败不应连累用户信息，实际 %+v`, list[0].UserInfo)
	}
}

/** TestKitRepositoryScanRowsIndependent 两行结果必须各自独立，后一行不能覆盖前一行 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryScanRowsIndependent(t *testing.T) {
	db := useTempDB(t, `scanrows`, kitschema.SQLForTable(`sys_user`)...)
	ctx := kitrepository.SystemContext(context.Background())
	for i, account := range []string{`first`, `second`} {
		if _, err := db.Exec(ctx, `INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ($1, $2, $3, 0, NULL, $4, $5, 'hash', NULL, 1, 3, NULL)`, `u`+strconv.Itoa(i), `2024-08-06 10:00:0`+strconv.Itoa(i), `2024-08-06 10:00:00`, account, `1380000000`+strconv.Itoa(i)); err != nil {
			t.Fatalf(`插入 %s 失败: %v`, account, err)
		}
	}
	list, err := kitrepository.SysUserRepo(db).GetList(ctx, kitrepository.SysUserDto{})
	if err != nil || len(list) != 2 || list[0].AccountNo != `second` || list[1].AccountNo != `first` || list[0].Id == list[1].Id {
		t.Fatalf(`两行扫描互相覆盖或顺序错误: %+v %v`, list, err)
	}
	for _, user := range list {
		if user.Remark != `` || user.Avatar != `` || user.WkNo != `` {
			t.Fatalf(`NULL 列应落为空串: %+v`, user)
		}
	}
}

/** TestKitRepositoryWhereCore 公共 id / idIn / ctime 片段的 SQL 与参数顺序 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryWhereCore(t *testing.T) {
	for _, c := range []struct {
		name, id, begin, end string
		idIn                 []string
		wantArgs             []any
		wantSQL              string
	}{
		{`全空`, ``, ``, ``, nil, nil, ``},
		{`仅 id`, `id1`, ``, ``, nil, []any{`id1`}, `id = $1`},
		{`仅 idIn`, ``, ``, ``, []string{`a`, `b`}, []any{`a`, `b`}, `id IN ($1, $2)`},
		{`仅起始时间`, ``, `2024-08-06`, ``, nil, []any{`2024-08-06`}, `ctime >= $1`},
		{`仅结束时间`, ``, ``, `2024-08-06`, nil, []any{`2024-08-06`}, `ctime <= $1`},
		{`三段齐上`, `id9`, `2024-08-06`, `2024-08-07`, []string{`a`}, []any{`id9`, `a`, `2024-08-06`, `2024-08-07`}, `id = $1 AND t.id IN ($2) AND t.ctime BETWEEN $3 AND $4`},
	} {
		var sb strings.Builder
		args := kitrepository.BuildWhere(c.id, c.idIn, c.begin, c.end, &sb)
		if !slices.Equal(args, c.wantArgs) || (c.wantSQL == `` && sb.Len() != 0) || (c.wantSQL != `` && !strings.Contains(sb.String(), c.wantSQL)) {
			t.Fatalf(`%s: got args=%v sql=%q want args=%v sql=%q`, c.name, args, sb.String(), c.wantArgs, c.wantSQL)
		}
	}
}

/** TestKitRepositoryWhereUser 账号精确命中，IgnoreRoot 必须把超管挡在外面 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryWhereUser(t *testing.T) {
	db := useTempDB(t, `whereuser`, kitschema.SQLForTable(`sys_user`)...)
	ctx := kitrepository.SystemContext(context.Background())
	for i, u := range []struct {
		account, phone string
		accountType    int
	}{{`admin`, `13800000001`, 1}, {`leftyer`, `13800000002`, 3}, {`other`, `13800000003`, 3}} {
		if _, err := db.Exec(ctx, `INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ($1, $2, $3, 0, '', $4, $5, 'hash', '', 1, $6, '')`, i, `2024-08-06 10:00:0`+strconv.Itoa(i), `2024-08-06 10:00:00`, u.account, u.phone, u.accountType); err != nil {
			t.Fatalf(`插入 %s 失败: %v`, u.account, err)
		}
	}
	repo := kitrepository.SysUserRepo(db)
	if list, err := repo.GetList(ctx, kitrepository.SysUserDto{AccountNo: `leftyer`}); err != nil || len(list) != 1 || list[0].AccountNo != `leftyer` {
		t.Fatalf(`账号精确匹配错误: %+v %v`, list, err)
	}
	all, err := repo.GetList(ctx, kitrepository.SysUserDto{IgnoreRoot: true})
	if err != nil || len(all) != 2 || slices.ContainsFunc(all, func(u *kitrepository.SysUser) bool { return u.AccountType == 1 }) {
		t.Fatalf(`IgnoreRoot 未排除超管: %+v %v`, all, err)
	}
	if full, err := repo.GetList(ctx, kitrepository.SysUserDto{}); err != nil || len(full) != 3 {
		t.Fatalf(`空条件应返回全部 3 行: %d %v`, len(full), err)
	}
}

/** TestKitRepositoryWhereLogKeyword 日志关键字走操作人子查询，标题与账号都要能命中 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryWhereLogKeyword(t *testing.T) {
	db := useTempDB(t, `wherelog`, slices.Concat(kitschema.SQLForTable(`sys_user`), kitschema.SQLForTable(`sys_log`))...)
	ctx := kitrepository.SystemContext(context.Background())
	if _, err := db.Exec(ctx, `INSERT INTO sys_user (id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno) VALUES ('u-op', $1, $1, 0, '', 'opuser', '13800000009', 'hash', '', 1, 3, '')`, `2024-08-06 10:00:00`); err != nil {
		t.Fatalf(`插入操作人失败: %v`, err)
	}
	for i, title := range []string{`登录成功`, `导出报表`} {
		if _, err := db.Exec(ctx, `INSERT INTO sys_log (id, ctime, utime, isdeleted, remark, logtitle, logdescription, operator, loglevel, logtype) VALUES ($1, $2, $2, 0, '', $3, '', 'u-op', 2, 0)`, i, `2024-08-06 10:00:0`+strconv.Itoa(i), title); err != nil {
			t.Fatalf(`插入日志失败: %v`, err)
		}
	}
	repo := kitrepository.SysLogRepo(db)
	if list, err := repo.GetList(ctx, kitrepository.SysLogDto{Keyword: `登录`}); err != nil || len(list) != 1 || list[0].LogTitle != `登录成功` {
		t.Fatalf(`标题关键字未命中: %+v %v`, list, err)
	}
	if list, err := repo.GetList(ctx, kitrepository.SysLogDto{Keyword: `opuser`}); err != nil || len(list) != 2 {
		t.Fatalf(`操作人账号关键字应命中 2 行: %d %v`, len(list), err)
	}
	if list, err := repo.GetList(ctx, kitrepository.SysLogDto{CtimeStart: `2024-08-06 10:00:00`, CtimeEnd: `2024-08-06 10:00:01`}); err != nil || len(list) != 2 {
		t.Fatalf(`双端区间应命中 2 行: %d %v`, len(list), err)
	}
}

/** kitSeedManyUser 直插 n 个用户，绕开逐条反射新增，保证大表用例跑得快 by:Leftyer dt:2024-08-06 */
func kitSeedManyUser(t *testing.T, db morekit.DBer, n int) []string {
	t.Helper()
	ctx := kitrepository.SystemContext(context.Background())
	ids := make([]string, n)
	for i := range n {
		ids[i] = fmt.Sprintf(`U%05d`, i)
		if _, err := db.Exec(ctx, `INSERT INTO sys_user (id,ctime,utime,isdeleted,accountno,isactive,accounttype) VALUES ($1,$2,$3,0,$4,1,2)`, ids[i], `2024-08-06 00:00:00`, `2024-08-06 00:00:00`, fmt.Sprintf(`acc%05d`, i)); err != nil {
			t.Fatalf(`播种用户失败: %v`, err)
		}
	}
	return ids
}

/** TestKitRepositoryGetPageSizeCap 前端传超大 pageSize 时按 500 截断，Total 仍为真实总数 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageSizeCap(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 520)
	repo := kitrepository.SysUserRepo(db)

	var dto kitrepository.SysUserDto
	dto.Page_Index, dto.Page_Size = 1, 9999
	res, err := repo.GetPage(ctx, dto)
	if err != nil {
		t.Fatalf(`GetPage 失败: %v`, err)
	}
	if len(res.List) != 500 {
		t.Fatalf(`单页条数=%d want 500`, len(res.List))
	}
	if res.Total != 520 {
		t.Fatalf(`Total=%d want 520`, res.Total)
	}
}

/** TestKitRepositoryGetPageSmallSize 前端明确要小页时按请求执行，只有非正数才回落默认 8 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageSmallSize(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 20)
	repo := kitrepository.SysUserRepo(db)
	for _, size := range []int{0, -1, 3, 8} {
		var dto kitrepository.SysUserDto
		dto.Page_Index, dto.Page_Size = 1, size
		res, err := repo.GetPage(ctx, dto)
		if err != nil {
			t.Fatalf(`GetPage size=%d 失败: %v`, size, err)
		}
		want := size
		if size <= 0 {
			want = 8
		}
		if len(res.List) != want {
			t.Fatalf(`size=%d 返回 %d 条, want %d`, size, len(res.List), want)
		}
		if res.Total != 20 {
			t.Fatalf(`size=%d Total=%d, want 20`, size, res.Total)
		}
	}
}

/** TestKitRepositoryGetPageBeyondLast 页码越过末页时 Total 仍给真实总数，不能被算成 0 把前端分页带跑偏 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryGetPageBeyondLast(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	kitSeedManyUser(t, db, 5)
	repo := kitrepository.SysUserRepo(db)

	var dto kitrepository.SysUserDto
	dto.Page_Index, dto.Page_Size = 9, 8
	res, err := repo.GetPage(ctx, dto)
	if err != nil {
		t.Fatalf(`GetPage 失败: %v`, err)
	}
	if len(res.List) != 0 {
		t.Fatalf(`越界页应返回 0 条，实际 %d`, len(res.List))
	}
	if res.Total != 5 {
		t.Fatalf(`越界页 Total=%d, want 5`, res.Total)
	}
}

/** TestKitRepositoryBatchRemoveChunk 一次软删除 1200 条不能因 SQLite 变量上限报错，且全部生效 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryBatchRemoveChunk(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	ids := kitSeedManyUser(t, db, 1200)
	repo := kitrepository.SysUserRepo(db)

	if err := repo.BatchRemove(ctx, ids); err != nil {
		t.Fatalf(`批量删除失败: %v`, err)
	}
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 0)
}

/** TestKitRepositoryBatchRemoveEmptyID 列表中途有空 id 时整体拒绝，不能删掉前面已经拼好的部分 by:Leftyer dt:2024-08-06 */
func TestKitRepositoryBatchRemoveEmptyID(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := newKitRepoSysDB(t)
	ids := kitSeedManyUser(t, db, 3)
	repo := kitrepository.SysUserRepo(db)

	if err := repo.BatchRemove(ctx, []string{ids[0], ``, ids[2]}); err == nil {
		t.Fatal(`含空 id 应报错`)
	}
	kitRepoCount(t, repo, kitrepository.SysUserDto{}, 3)
}
