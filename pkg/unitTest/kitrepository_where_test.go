/** kitrepository_where_test.go 公共 WHERE 片段与各实体过滤语义 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/internal/kitschema"
)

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
