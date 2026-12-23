/** kitschema.go 内置系统/审批表 DDL 的单一来源与作用域过滤 by:Leftyer dt:2024-08-06 */

package kitschema

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
)

/** designer.sql 为 PostgreSQL / SQLite 共用 DDL，禁止在执行期修改 by:Leftyer dt:2024-08-06 */
//go:embed designer.sql
var designerSQL string

const (
	/** 系统表前缀 sys_ by:Leftyer dt:2024-08-06 */
	ScopeSys = `sys`
	/** 审批表前缀 biz_ by:Leftyer dt:2024-08-06 */
	ScopeBiz = `biz`
)

/** 匹配 CREATE TABLE 或 CREATE INDEX ... ON 后的表名 by:Leftyer dt:2024-08-06 */
var tableRefPattern = regexp.MustCompile(`(?i)\b(?:TABLE|ON)\s+(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)`)

/** 剥离 DDL 注释，避免注释中的 ON/TABLE 干扰表名解析 by:Leftyer dt:2024-08-06 */
var blockCommentPattern = regexp.MustCompile(`(?s)/\*.*?\*/`)

/** 剥离 -- 行注释；否则注释里出现分号会把一条 DDL 拦腰切断 by:Leftyer dt:2024-08-06 */
var lineCommentPattern = regexp.MustCompile(`(?m)--[^\n]*`)

/** 单条可执行 DDL 及其归属表 by:Leftyer dt:2024-08-06 */
type Statement struct {
	Table string
	SQL   string
}

/** 启动时拆分一次，后续只读 by:Leftyer dt:2024-08-06 */
var statements = splitStatements(designerSQL)

/** 以分号切分 DDL，并解析所属表名 by:Leftyer dt:2024-08-06 */
func splitStatements(raw string) []Statement {
	cleaned := lineCommentPattern.ReplaceAllString(blockCommentPattern.ReplaceAllString(raw, "\n"), ``)
	parts := strings.Split(cleaned, `;`)
	out := make([]Statement, 0, len(parts))
	for _, part := range parts {
		stmt := strings.TrimSpace(part)
		if stmt == `` || !strings.Contains(strings.ToUpper(stmt), `CREATE `) {
			continue
		}
		table := ``
		if match := tableRefPattern.FindStringSubmatch(stmt); len(match) == 2 {
			table = strings.ToLower(match[1])
		}
		out = append(out, Statement{Table: table, SQL: stmt + `;`})
	}
	return out
}

/** 按表名前缀判定作用域 by:Leftyer dt:2024-08-06 */
func ScopeOf(table string) string {
	switch {
	case strings.HasPrefix(table, `sys_`):
		return ScopeSys
	case strings.HasPrefix(table, `biz_`):
		return ScopeBiz
	default:
		return ``
	}
}

/** 返回指定作用域内可幂等执行的 DDL；不传作用域返回全部 by:Leftyer dt:2024-08-06 */
func SQL(scopes ...string) ([]string, error) {
	wanted, err := scopeSet(scopes...)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(statements))
	for _, stmt := range statements {
		if _, inScope := wanted[ScopeOf(stmt.Table)]; wanted != nil && !inScope {
			continue
		}
		out = append(out, stmt.SQL)
	}
	return out, nil
}

/** 返回指定作用域内的表名（去重、保持 DDL 顺序） by:Leftyer dt:2024-08-06 */
func Tables(scope string) []string {
	wanted, err := scopeSet(scope)
	if err != nil {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	for _, stmt := range statements {
		if stmt.Table == `` {
			continue
		}
		if _, dup := seen[stmt.Table]; dup {
			continue
		}
		if _, inScope := wanted[ScopeOf(stmt.Table)]; wanted != nil && !inScope {
			continue
		}
		seen[stmt.Table] = struct{}{}
		out = append(out, stmt.Table)
	}
	return out
}

/** 返回单表的 DDL（建表 + 索引） by:Leftyer dt:2024-08-06 */
func SQLForTable(table string) []string {
	table = strings.ToLower(table)
	var out []string
	for _, stmt := range statements {
		if stmt.Table == table {
			out = append(out, stmt.SQL)
		}
	}
	return out
}

/** 校验作用域参数；空参数表示全部 by:Leftyer dt:2024-08-06 */
func scopeSet(scopes ...string) (map[string]struct{}, error) {
	filtered := make([]string, 0, len(scopes))
	for _, scope := range scopes {
		if scope != `` {
			filtered = append(filtered, scope)
		}
	}
	if len(filtered) == 0 {
		return nil, nil
	}
	wanted := make(map[string]struct{}, len(filtered))
	for _, scope := range filtered {
		switch scope {
		case ScopeSys, ScopeBiz:
			wanted[scope] = struct{}{}
		default:
			return nil, fmt.Errorf(`kitschema: 未知作用域 %q`, scope)
		}
	}
	return wanted, nil
}
