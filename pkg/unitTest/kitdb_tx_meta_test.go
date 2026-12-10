/** kitdb_tx_meta_test.go 事务内元数据查询与回滚回归 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** TestKitDBTransactMetaSingleConn 单连接池下事务内查表结构必须走事务连接，不能被自己阻塞 by:Leftyer dt:2024-08-06 */
func TestKitDBTransactMetaSingleConn(t *testing.T) {
	db := openTempDB(t, `txmeta`, 1)
	ctx, cancel := context.WithTimeout(kitrepository.SystemContext(context.Background()), 10*time.Second)
	t.Cleanup(cancel)
	if err := kitdb.ExecAll(ctx, db, `test`, `CREATE TABLE t1 (id TEXT PRIMARY KEY, name TEXT);`); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	done := make(chan error, 1)
	go func() {
		done <- kitdb.Transact(ctx, db, func(tx kitdb.DBer) error {
			names, err := tx.GetTableNames(ctx)
			if err != nil || !slices.Contains(names, `t1`) {
				return fmt.Errorf(`事务内未查到表 t1: %v %v`, names, err)
			}
			if columns, err := tx.GetTableColumns(ctx, `t1`); err != nil || len(columns) != 2 || columns[0].Name != `id` {
				return fmt.Errorf(`事务内列元信息不符: %+v %v`, columns, err)
			}
			_, err = tx.Exec(ctx, `INSERT INTO t1 (id, name) VALUES ($1, $2)`, `k1`, `a`)
			return err
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf(`事务执行失败: %v`, err)
		}
	case <-ctx.Done():
		t.Fatal(`事务内查元数据被单连接池阻塞，应走 tx 连接`)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t1`).Scan(&count); err != nil || count != 1 {
		t.Fatalf(`事务未提交: count=%d err=%v`, count, err)
	}
}

/** TestKitDBTransactRollback 回调返回错误必须整体回滚，连接保持可用 by:Leftyer dt:2024-08-06 */
func TestKitDBTransactRollback(t *testing.T) {
	db := openTempDB(t, `txrollback`, 0)
	ctx := kitrepository.SystemContext(context.Background())
	if err := kitdb.ExecAll(ctx, db, `test`, `CREATE TABLE t2 (id TEXT PRIMARY KEY);`); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	wantErr := context.Canceled
	if err := kitdb.Transact(ctx, db, func(tx kitdb.DBer) error {
		if _, err := tx.Exec(ctx, `INSERT INTO t2 (id) VALUES ($1)`, `x`); err != nil {
			return err
		}
		return wantErr
	}); err != wantErr {
		t.Fatalf(`回滚场景应原样返回回调错误，实际 %v`, err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t2`).Scan(&count); err != nil || count != 0 {
		t.Fatalf(`事务未回滚: count=%d err=%v`, count, err)
	}
	if err := db.QueryRow(ctx, `SELECT 1`).Scan(new(int)); err != nil {
		t.Fatalf(`回滚后连接不可用: %v`, err)
	}
}
