/* kitdb_exec.go 初始化 SQL 顺序执行与失败日志注入 by:Leftyer dt:2026-11-09 */

package kitdb

import "context"

var logger func(format string, args ...any)

/** SetLogger 注入执行失败日志；format 与 args 与 fmt.Sprintf 一致 */
func SetLogger(log func(format string, args ...any)) {
	logger = log
}

/** ExecSQL 执行单条初始化语句，失败时按 tag 记录错误日志 */
func ExecSQL(ctx context.Context, db DBer, tag string, query string, args ...any) error {
	if _, err := db.Exec(ctx, query, args...); err != nil {
		if logger != nil {
			logger("[%s][ERROR] : %v", tag, err)
		}
		return err
	}
	return nil
}

/** ExecAll 顺序执行多条初始化语句，遇错即停 */
func ExecAll(ctx context.Context, db DBer, tag string, queries ...string) error {
	for _, q := range queries {
		if err := ExecSQL(ctx, db, tag, q); err != nil {
			return err
		}
	}
	return nil
}
