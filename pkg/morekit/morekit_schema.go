/** morekit_schema.go 内置表结构与模块重置门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"context"
	"fmt"
	"regexp"

	"github.com/LeftyerPro/more-kit/internal/kitdb"
	"github.com/LeftyerPro/more-kit/internal/kitschema"
)

/** 重置表名白名单，禁止拼接未校验的表名 by:Leftyer dt:2024-08-06 */
var resetTablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

/** SchemaVersion 系统表结构版本；改动 sys_ 表结构必须递增，老库不做自动迁移 by:Leftyer dt:2024-08-06 */
const SchemaVersion = 1

/** DBInitSysSchema 幂等创建全部 sys_ 系统表与索引，并校验库内结构版本 by:Leftyer dt:2024-08-06 */
func DBInitSysSchema(ctx context.Context, db DBer) error {
	if err := dbInitSchema(ctx, db, kitschema.ScopeSys); err != nil {
		return err
	}
	return ensureSchemaVersion(ctx, db)
}

/** ensureSchemaVersion 空库写入当前版本，之后只做等值校验；不一致拒绝启动，由使用者删库重建 by:Leftyer dt:2024-08-06 */
func ensureSchemaVersion(ctx context.Context, db DBer) error {
	if _, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS sys_schema_version (version integer NOT NULL)`); err != nil {
		return fmt.Errorf(`创建结构版本表失败: %w`, err)
	}
	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_schema_version`).Scan(&total); err != nil {
		return fmt.Errorf(`读取结构版本记录数失败: %w`, err)
	}
	if total == 0 {
		if _, err := db.Exec(ctx, `INSERT INTO sys_schema_version (version) VALUES ($1)`, SchemaVersion); err != nil {
			return fmt.Errorf(`写入结构版本失败: %w`, err)
		}
		return nil
	}
	var current int
	if err := db.QueryRow(ctx, `SELECT version FROM sys_schema_version`).Scan(&current); err != nil {
		return fmt.Errorf(`读取结构版本失败: %w`, err)
	}
	if current != SchemaVersion {
		return fmt.Errorf(`数据库结构版本不匹配（库内 %d，程序 %d）：不做自动迁移，请删除数据库文件后重建`, current, SchemaVersion)
	}
	return nil
}

/** DBInitBizSchema 幂等创建全部 biz_ 审批表与索引 by:Leftyer dt:2024-08-06 */
func DBInitBizSchema(ctx context.Context, db DBer) error {
	return dbInitSchema(ctx, db, kitschema.ScopeBiz)
}

/** DBInitSchema 按作用域建表；不传作用域表示全部 by:Leftyer dt:2024-08-06 */
func DBInitSchema(ctx context.Context, db DBer, scopes ...string) error {
	return dbInitSchema(ctx, db, scopes...)
}

/** dbInitSchema 读取内置 DDL 并顺序执行 by:Leftyer dt:2024-08-06 */
func dbInitSchema(ctx context.Context, db DBer, scopes ...string) error {
	queries, err := kitschema.SQL(scopes...)
	if err != nil {
		return err
	}
	if len(queries) == 0 {
		return nil
	}
	if err := DBExecAll(ctx, db, `DBInitSchema`, queries...); err != nil {
		return fmt.Errorf(`初始化数据库表结构失败: %w`, err)
	}
	return nil
}

/** DBResetTables 逐表执行 DELETE -> 内置 DDL 补建（IF NOT EXISTS，不修改既有结构）-> 宿主种子 SQL。 by:Leftyer dt:2024-08-06 */
func DBResetTables(ctx context.Context, db DBer, tables []string, seeds map[string][]string) ([]string, error) {
	done := make([]string, 0, len(tables))
	seen := make(map[string]bool, len(tables))
	valid := make([]string, 0, len(tables))
	for _, table := range tables {
		if !resetTablePattern.MatchString(table) {
			return done, fmt.Errorf(`无效的表名 %q`, table)
		}
		if seen[table] {
			continue
		}
		seen[table] = true
		valid = append(valid, table)
	}
	if len(valid) == 0 {
		return done, nil
	}
	var finished []string
	err := kitdb.Transact(ctx, db, func(tx kitdb.DBer) error {
		finished = nil
		for _, table := range valid {
			if err := DBExecSQL(ctx, tx, `DBResetTables-`+table, `DELETE FROM `+table); err != nil {
				return fmt.Errorf(`清空 %s 表失败: %w`, table, err)
			}
			if ddl := kitschema.SQLForTable(table); len(ddl) > 0 {
				if err := DBExecAll(ctx, tx, `DBResetTables-`+table, ddl...); err != nil {
					return fmt.Errorf(`补建 %s 表结构失败: %w`, table, err)
				}
			}
			if sqls := seeds[table]; len(sqls) > 0 {
				if err := DBExecAll(ctx, tx, `DBResetTables-`+table, sqls...); err != nil {
					return fmt.Errorf(`重建 %s 种子数据失败: %w`, table, err)
				}
			}
			finished = append(finished, table)
		}
		return nil
	})
	if err != nil {
		return done, err
	}
	return finished, nil
}
