/* morekit_ResetTables_test.go 重置表事务化与启动装配校验用例 by:Leftyer dt:2026-12-03 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestResetTablesRollsBack 种子语句写坏时，前面已执行的 DELETE 必须一起回滚 by:Leftyer dt:2026-12-03 */
func TestResetTablesRollsBack(t *testing.T) {
	ctx := context.Background()
	db := openSchemaDB(t)
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder)
		 VALUES ('keep', '2026-01-01 00:00:00', '2026-01-01 00:00:00', 0, '', 'KEEP', '1', 1, 1)`,
	); err != nil {
		t.Fatalf("写入字典失败: %v", err)
	}

	done, err := morekit.DBResetTables(ctx, db, []string{"sys_dict"}, map[string][]string{
		"sys_dict": {`INSERT INTO sys_dict (nope) VALUES (1)`},
	})
	if err == nil {
		t.Fatalf("坏种子语句应当报错，实际成功: %v", done)
	}
	if len(done) != 0 {
		t.Fatalf("失败的批次不应记成已完成: %v", done)
	}

	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_dict WHERE dickey = 'KEEP'`).Scan(&total); err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	if total != 1 {
		t.Fatalf("DELETE 未回滚，原数据丢了: %d 条", total)
	}
}

/* TestResetTablesRejectsBadName 非法表名在任何写操作前就被拒 by:Leftyer dt:2026-12-03 */
func TestResetTablesRejectsBadName(t *testing.T) {
	db := openSchemaDB(t)
	done, err := morekit.DBResetTables(
		context.Background(), db, []string{"sys_dict; DROP TABLE sys_user"}, nil,
	)
	if err == nil || !strings.Contains(err.Error(), "无效的表名") {
		t.Fatalf("非法表名应被拒绝: done=%v err=%v", done, err)
	}
	if len(done) != 0 {
		t.Fatalf("非法表名不应产生已完成项: %v", done)
	}
}

/* TestBootstrapValidatesRequiredFields 缺库名或缓存目录名时直接报错，不落盘 by:Leftyer dt:2026-12-03 */
func TestBootstrapValidatesRequiredFields(t *testing.T) {
	if _, err := morekit.Bootstrap(morekit.BootstrapConfig{}); err == nil ||
		!strings.Contains(err.Error(), "数据库名不能为空") {
		t.Fatalf("缺库名应报错: %v", err)
	}
	if _, err := morekit.Bootstrap(morekit.BootstrapConfig{DBName: "kit_boot"}); err == nil ||
		!strings.Contains(err.Error(), "缓存目录名不能为空") {
		t.Fatalf("缺缓存目录名应报错: %v", err)
	}
}
