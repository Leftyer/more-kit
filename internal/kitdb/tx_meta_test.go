/* tx_meta_test.go 事务内元数据查询与单连接池死锁回归 by:Leftyer dt:2024-08-06 */

package kitdb

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

/* TestSQLiteTransactMetaSingleConn 单连接池下事务内查表结构必须在本事务内完成，否则阻塞到超时 by:Leftyer dt:2024-08-06 */
func TestSQLiteTransactMetaSingleConn(t *testing.T) {
	db, err := DBCore(DBConfig{DBType: DBTypeSQLite, ConnStr: t.TempDir(), DBName: "txmeta", MaxOpenConn: 1})
	if err != nil {
		t.Fatalf("打开 SQLite 失败: %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ExecAll(ctx, db, "test", `CREATE TABLE t1 (id TEXT PRIMARY KEY, name TEXT);`); err != nil {
		t.Fatalf("建表失败: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- Transact(ctx, db, func(tx DBer) error {
			names, err := tx.GetTableNames(ctx)
			if err != nil {
				return err
			}
			found := false
			for _, name := range names {
				if name == "t1" {
					found = true
				}
			}
			if !found {
				t.Errorf("事务内未查到表 t1，实际 %v", names)
			}
			columns, err := tx.GetTableColumns(ctx, "t1")
			if err != nil {
				return err
			}
			if len(columns) != 2 || columns[0].Name != "id" || columns[1].Name != "name" {
				t.Errorf("事务内列元信息不符: %+v", columns)
			}
			_, err = tx.Exec(ctx, `INSERT INTO t1 (id, name) VALUES ($1, $2)`, "k1", "a")
			return err
		})
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("事务执行失败: %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("事务内查元数据被单连接池阻塞（死锁），应走 tx 连接")
	}

	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t1`).Scan(&count); err != nil {
		t.Fatalf("提交后查询失败: %v", err)
	}
	if count != 1 {
		t.Fatalf("事务未提交，行数 %d", count)
	}
}

/* TestSQLiteTransactRollback 回调返回错误必须整体回滚 by:Leftyer dt:2024-08-06 */
func TestSQLiteTransactRollback(t *testing.T) {
	dir := t.TempDir()
	db, err := DBCore(DBConfig{DBType: DBTypeSQLite, ConnStr: dir, DBName: "txrollback"})
	if err != nil {
		t.Fatalf("打开 SQLite 失败: %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	if err := ExecAll(ctx, db, "test", `CREATE TABLE t2 (id TEXT PRIMARY KEY);`); err != nil {
		t.Fatalf("建表失败: %v", err)
	}
	wantErr := context.Canceled
	if err := Transact(ctx, db, func(tx DBer) error {
		if _, err := tx.Exec(ctx, `INSERT INTO t2 (id) VALUES ($1)`, "x"); err != nil {
			return err
		}
		return wantErr
	}); err != wantErr {
		t.Fatalf("回滚场景应原样返回回调错误，实际 %v", err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM t2`).Scan(&count); err != nil {
		t.Fatalf("查询失败: %v", err)
	}
	if count != 0 {
		t.Fatalf("事务未回滚，残留 %d 行", count)
	}
	if err := db.QueryRow(ctx, `SELECT 1`).Scan(new(int)); err != nil {
		t.Fatalf("回滚后连接不可用: %v", err)
	}
	if filepath.Base(dir) == "" {
		t.Fatal("临时目录异常")
	}
}
