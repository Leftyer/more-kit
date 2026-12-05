/* where_builder_test.go Where 构建器的 SQL 与参数顺序回归 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"reflect"
	"strings"
	"testing"
)

/* flatten 折叠空白，避免断言受空格数量影响 by:Leftyer dt:2024-08-06 */
func flatten(sql string) string { return strings.Join(strings.Fields(sql), " ") }

/* TestBuildWhereCore: 公共 id / idIn / ctime 片段的占位符顺序 by:Leftyer dt:2024-08-06 */
func TestBuildWhereCore(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		idIn    []string
		from    string
		to      string
		want    string
		wantArg []any
	}{
		{"空条件", "", nil, "", "", "", nil},
		{"id", "i1", nil, "", "", "AND t.id = $1", []any{"i1"}},
		{"idIn", "", []string{"a", "b"}, "", "", "AND t.id IN ($1, $2)", []any{"a", "b"}},
		{"区间", "", nil, "s", "e", "AND t.ctime BETWEEN $1 AND $2", []any{"s", "e"}},
		{"仅起点", "", nil, "s", "", "AND t.ctime >= $1", []any{"s"}},
		{"仅终点", "", nil, "", "e", "AND t.ctime <= $1", []any{"e"}},
		{"全量", "i", []string{"a"}, "s", "e",
			"AND t.id = $1 AND t.id IN ($2) AND t.ctime BETWEEN $3 AND $4", []any{"i", "a", "s", "e"}},
	}
	for _, c := range cases {
		var sb strings.Builder
		args := BuildWhere(c.id, c.idIn, c.from, c.to, &sb)
		if got := flatten(sb.String()); got != c.want {
			t.Fatalf("%s: sql = %q, want %q", c.name, got, c.want)
		}
		if !reflect.DeepEqual(args, c.wantArg) {
			t.Fatalf("%s: args = %v, want %v", c.name, args, c.wantArg)
		}
	}
}

/* TestWhereClauseParity: 典型仓储构建器的完整片段与参数顺序 by:Leftyer dt:2024-08-06 */
func TestWhereClauseParity(t *testing.T) {
	t.Run("sys_user 精确+模糊组+IgnoreRoot", func(t *testing.T) {
		var dto SysUserDto
		dto.Id, dto.AccountNo, dto.AccountLike, dto.PhoneLike = "i", "acc", "al", "pl"
		dto.IsActive, dto.IgnoreRoot = 1, true
		assertWhere(t, func(sb *strings.Builder) ([]any, error) { return buildSysUserWhere(dto, sb) },
			"AND t.id = $1 AND t.accounttype <> 1 AND t.accountno = $2 AND (1=0 OR t.accountno LIKE $3"+
				" OR t.phone LIKE $4 ) AND t.isactive = $5",
			[]any{"i", "acc", "%al%", "%pl%", 1})
	})

	t.Run("sys_org 顶层哨兵 0 绑定空串", func(t *testing.T) {
		var dto SysOrgDto
		dto.Id, dto.ParentId = "o1", "0"
		assertWhere(t, func(sb *strings.Builder) ([]any, error) { return buildSysOrgWhere(dto, sb) },
			"AND t.id = $1 AND t.parentid = $2", []any{"o1", ""})
	})

	t.Run("sys_log 关键字子查询+区间", func(t *testing.T) {
		var dto SysLogDto
		dto.Keyword, dto.CtimeStart, dto.CtimeEnd = "k", "s", "e"
		assertWhere(t, func(sb *strings.Builder) ([]any, error) { return buildSysLogWhere(dto, sb) },
			"AND (t.logtitle LIKE $1 OR t.operator IN (SELECT id FROM sys_user WHERE accountno LIKE $2))"+
				" AND t.ctime BETWEEN $3 AND $4",
			[]any{"%k%", "%k%", "s", "e"})
	})

	t.Run("biz_approval_task 单端时间退化为 >=", func(t *testing.T) {
		var dto BizApprovalTaskDto
		dto.ApprovalId, dto.BizId, dto.BizIdLike, dto.TaskStatus = "a1", "b1", "bl", 2
		dto.BeginTaskDoneTime = "s"
		assertWhere(t, func(sb *strings.Builder) ([]any, error) { return buildBizApprovalTaskWhere(dto, sb) },
			"AND t.approval_id = $1 AND t.biz_id = $2 AND t.biz_id LIKE $3 AND t.task_status = $4"+
				" AND t.task_done_time >= $5",
			[]any{"a1", "b1", "%bl%", 2, "s"})
	})

	t.Run("空 DTO 不产生任何片段", func(t *testing.T) {
		assertWhere(t, func(sb *strings.Builder) ([]any, error) { return buildSysDictWhere(SysDictDto{}, sb) }, "", nil)
	})
}

/* assertWhere 执行构建器并比对折叠后的 SQL 与参数 by:Leftyer dt:2024-08-06 */
func assertWhere(t *testing.T, build func(*strings.Builder) ([]any, error), want string, wantArgs []any) {
	t.Helper()
	var sb strings.Builder
	args, err := build(&sb)
	if err != nil {
		t.Fatal(err)
	}
	if got := flatten(sb.String()); got != want {
		t.Fatalf("sql = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args = %v, want %v", args, wantArgs)
	}
}
