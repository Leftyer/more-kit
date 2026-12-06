/** morekit_AppData_test.go 应用名目录校验、nil 值 SQL 转义与快照占位符兼容的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestAppDataPathRejectsSeparator 应用名带分隔符或为 . / .. 时直接拒绝，不能跳出配置根目录 by:Leftyer dt:2024-08-06 */
func TestAppDataPathRejectsSeparator(t *testing.T) {
	for _, name := range []string{`../evil`, `a\b`, `a/b`, `.`, `..`} {
		if got, err := morekit.AppDataPath(name); err == nil {
			t.Fatalf(`应用名 %q 应被拒绝，实际返回 %q`, name, got)
		}
	}
	got, err := morekit.AppDataPath(`moreKit`)
	if err != nil {
		t.Fatalf(`正常应用名失败: %v`, err)
	}
	if !strings.HasSuffix(got, `moreKit`) {
		t.Fatalf(`目录=%q 应以应用名结尾`, got)
	}
}

/** TestSqlQuoteNil SqlQuote(nil) 必须产出 NULL，不能变成空串改变比较语义 by:Leftyer dt:2024-08-06 */
func TestSqlQuoteNil(t *testing.T) {
	if got := morekit.SqlQuote(nil); got != `NULL` {
		t.Fatalf(`nil 转义=%q want NULL`, got)
	}
	if got := morekit.SqlQuote(`it's`); got != `'it''s'` {
		t.Fatalf(`引号转义=%q`, got)
	}
}

/** TestSnapshotPostgresPlaceholder 快照表使用 $N 占位符，SQLite 下同样能建表与读写 by:Leftyer dt:2024-08-06 */
func TestSnapshotPostgresPlaceholder(t *testing.T) {
	db := openSchemaDB(t)
	store, err := morekit.NewSQLiteSnapshotStore(db, `pg_style_state`)
	if err != nil {
		t.Fatalf(`建快照表失败: %v`, err)
	}
	if err := store.Save(`k`, []byte(`v1`)); err != nil {
		t.Fatalf(`写入失败: %v`, err)
	}
	if err := store.Save(`k`, []byte(`v2`)); err != nil {
		t.Fatalf(`UPSERT 失败: %v`, err)
	}
	got, err := store.Load(`k`)
	if err != nil {
		t.Fatalf(`读取失败: %v`, err)
	}
	if string(got) != `v2` {
		t.Fatalf(`读取=%q want v2`, got)
	}
	if missing, err := store.Load(`nope`); err != nil || missing != nil {
		t.Fatalf(`缺失键应返回 nil,nil 实际 %q,%v`, missing, err)
	}
}
