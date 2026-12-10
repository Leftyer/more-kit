/** kitrepository_order_test.go 排序字段白名单与实际排序行为 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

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
