/* kitdb_type_test.go 列类型推断与 SQLite 库名白名单用例 by:Leftyer dt:2026-12-03 */

package unitTest

import (
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestDBColumnTypeByValue 整数不得落成 REAL，浮点保留 REAL by:Leftyer dt:2026-12-03 */
func TestDBColumnTypeByValue(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{1, "INTEGER"},
		{int64(1 << 60), "INTEGER"},
		{uint8(3), "INTEGER"},
		{1.5, "REAL"},
		{float32(2), "REAL"},
		{true, "INTEGER"},
		{"x", "TEXT"},
		{nil, "TEXT"},
	}
	for _, c := range cases {
		if got := morekit.DBColumnType(c.value); got != c.want {
			t.Fatalf("DBColumnType(%v)=%s want %s", c.value, got, c.want)
		}
	}
}

/* TestSQLiteRejectsBadDBName 空库名与带路径分隔符的库名必须在建库前被拒 by:Leftyer dt:2026-12-03 */
func TestSQLiteRejectsBadDBName(t *testing.T) {
	bad := []string{"", "../escape", `a\b`, "a/b", "x.db"}
	for _, name := range bad {
		db, err := morekit.DBCore(morekit.DBConfig{
			DBType: morekit.DBTypeSQLite, DBName: name, ConnStr: t.TempDir(),
		})
		if err == nil {
			_ = db.Close()
			t.Fatalf("库名 %q 应被拒绝", name)
		}
	}
	ok, err := morekit.DBCore(morekit.DBConfig{
		DBType: morekit.DBTypeSQLite, DBName: "kit_type-01", ConnStr: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("合法库名不应失败: %v", err)
	}
	_ = ok.Close()
}
