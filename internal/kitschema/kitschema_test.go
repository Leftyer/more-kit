/* kitschema_test.go 内置 DDL 拆分、作用域过滤与注释剥离验证 by:Leftyer dt:2024-08-06 */

package kitschema

import (
	"strings"
	"testing"
)

/* TestStatementsWellFormed 每条 DDL 都必须解析出表名，且不含任何注释残留 by:Leftyer dt:2024-08-06 */
func TestStatementsWellFormed(t *testing.T) {
	if len(statements) < 10 {
		t.Fatalf("DDL 拆分结果异常，仅 %d 条", len(statements))
	}
	for _, stmt := range statements {
		if stmt.Table == "" {
			t.Fatalf("DDL 未解析出表名: %.80s", stmt.SQL)
		}
		if strings.Contains(stmt.SQL, "--") || strings.Contains(stmt.SQL, "/*") {
			t.Fatalf("DDL 残留注释: %.80s", stmt.SQL)
		}
		if !strings.HasSuffix(stmt.SQL, ";") {
			t.Fatalf("DDL 未以分号收尾: %.80s", stmt.SQL)
		}
	}
}

/* TestSQLScopeFilter 分作用域取的 DDL 之和必须等于全量，未知作用域必须报错 by:Leftyer dt:2024-08-06 */
func TestSQLScopeFilter(t *testing.T) {
	all, err := SQL()
	if err != nil {
		t.Fatalf("全量取 DDL 失败: %v", err)
	}
	sys, err := SQL(ScopeSys)
	if err != nil {
		t.Fatalf("取 sys 作用域失败: %v", err)
	}
	biz, err := SQL(ScopeBiz)
	if err != nil {
		t.Fatalf("取 biz 作用域失败: %v", err)
	}
	if len(sys)+len(biz) != len(all) {
		t.Fatalf("作用域漏表：全量 %d，sys %d + biz %d", len(all), len(sys), len(biz))
	}
	for _, stmt := range append(append([]string{}, sys...), biz...) {
		if strings.Contains(stmt, "CREATE TABLE IF NOT EXISTS ") == false && strings.Contains(stmt, "CREATE INDEX") == false {
			t.Fatalf("未识别的 DDL 类型: %.60s", stmt)
		}
	}
	if _, err := SQL("unknown"); err == nil {
		t.Fatal("未知作用域必须报错")
	}
}

/* TestTablesAndSQLForTable 表名去重且顺序稳定，单表 DDL 能取全 by:Leftyer dt:2024-08-06 */
func TestTablesAndSQLForTable(t *testing.T) {
	tables := Tables(ScopeSys)
	if len(tables) == 0 {
		t.Fatal("sys 作用域表名为空")
	}
	seen := map[string]bool{}
	for _, table := range tables {
		if seen[table] {
			t.Fatalf("表名重复: %s", table)
		}
		seen[table] = true
		if !strings.HasPrefix(table, "sys_") {
			t.Fatalf("sys 作用域混入非系统表: %s", table)
		}
		if len(SQLForTable(strings.ToUpper(table))) == 0 {
			t.Fatalf("表 %s 取不到 DDL", table)
		}
	}
}
