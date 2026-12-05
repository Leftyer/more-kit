/* kitdb_exec.go 初始化 SQL 顺序执行与失败日志注入 by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"context"
	"fmt"
)

var logger func(format string, args ...any)

/* SetLogger 注入执行失败日志；format 与 args 与 fmt.Sprintf 一致 by:Leftyer dt:2024-08-06 */
func SetLogger(log func(format string, args ...any)) {
	logger = log
}

/* ExecSQL 执行单条初始化语句，失败时按 tag 记录错误日志 by:Leftyer dt:2024-08-06 */
func ExecSQL(ctx context.Context, db DBer, tag string, query string, args ...any) error {
	if _, err := db.Exec(ctx, query, args...); err != nil {
		if logger != nil {
			logger("[%s][ERROR] : %v", tag, err)
		}
		return fmt.Errorf("执行初始化 SQL（%s）: %w", tag, err)
	}
	return nil
}

/* ExecAll 顺序执行多条初始化语句，遇错即停；错误带上失败语句序号便于定位批次内位置 by:Leftyer dt:2024-08-06 */
func ExecAll(ctx context.Context, db DBer, tag string, queries ...string) error {
	for i, q := range queries {
		if err := ExecSQL(ctx, db, tag, q); err != nil {
			return fmt.Errorf("初始化 SQL 批次（%s）第 %d 条: %w", tag, i+1, err)
		}
	}
	return nil
}
