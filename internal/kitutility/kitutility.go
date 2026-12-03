/* kitutility.go Cross-cutting utilities, base entities, and pagination contracts by:Leftyer dt:2025-11-01 */

package kitutility

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

/* AppDataPath: OS-aware config-dir resolver (Win:AppData / Darwin:Library/AS / Linux:XDG or ~/.config) dt:2025-03-10 */
func AppDataPath(appName string) (string, error) {
	var base string
	switch runtime.GOOS {
	case "windows":
		base = os.Getenv("AppData")
	case "darwin":
		base = filepath.Join(os.Getenv("HOME"), "Library", "Application Support")
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			base = xdg
		} else {
			base = filepath.Join(os.Getenv("HOME"), ".config")
		}
	}
	full := filepath.Join(base, appName)
	return full, os.MkdirAll(full, 0o755)
}

/* APIResult: legacy wire envelope. NOTE: Code is float64 for historical reasons, do not widen. */
type APIResult struct {
	Code    float64 `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data"`
}

/* Fail: shorthand error APIResult (Code:0 convention) by:Leftyer dt:2026-10-15 */
func Fail(message string) APIResult {
	return APIResult{Code: 0, Message: message}
}

/** BaseIdEntity: identity root for ALL persisted entities (consumed by 22 repo files) by:Leftyer dt:2026-06-29 */
type BaseIdEntity struct {
	Id string `db:"id" json:"id"`
}

/** BasePageEntity: pagination carrier, NOT a db column (db:"-") by:Leftyer dt:2026-06-29 */
type BasePageEntity struct {
	BaseIdEntity
	Page_Index int `db:"-" json:"pageIndex,omitempty"`
	Page_Size  int `db:"-" json:"pageSize,omitempty"`
}

/** BaseEntity: full audit+query-hydrate base. Inherited by every Sys* struct.
 * IsDeleted is json-hidden (never leak soft-delete to wire).
 * IdIn/BeginCTime/EndCTime/SortField/SortType are the SOURCE of BuildWhere() params.
 * by:Leftyer dt:2026-06-29 */
type BaseEntity struct {
	BasePageEntity
	CTime     string `db:"ctime" json:"ctime"`
	UTime     string `db:"utime" json:"utime"`
	IsDeleted int    `db:"isdeleted" json:"-"`
	Remark    string `db:"remark" json:"remark"`

	/* --- Query-only hydrate slots (never persisted) --- */
	IdIn       []string `db:"-" json:"idIn,omitempty"`
	BeginCTime string   `db:"-" json:"beginCTime,omitempty"`
	EndCTime   string   `db:"-" json:"endCTime,omitempty"`
	SortField  string   `db:"-" json:"sortField,omitempty"`
	SortType   string   `db:"-" json:"sortType,omitempty"`
}

/*
 * QueryAuditShadow: audit-field shadow layer for Query structs.
 * Re-declares Id/CTime/UTime/Remark with omitempty so Wails bindings emit them as optional (?),
 * letting callers pass only the fields they filter by (e.g. { title: kw }) instead of a full zero-value DTO.
 * json unmarshal and copier both resolve the outer (shadow) field first; mapper Query->Dto copies by
 * field name, so repository WHERE semantics (zero value = no filter) are unchanged.
 * by:Leftyer dt:2026-11-19
 */
type QueryAuditShadow struct {
	Id     string `db:"-" json:"id,omitempty"`
	CTime  string `db:"-" json:"ctime,omitempty"`
	UTime  string `db:"-" json:"utime,omitempty"`
	Remark string `db:"-" json:"remark,omitempty"`
}

/*
  - PageResult[T]: generic paginated response wrapper (List is pointer-slice, Total from COUNT(*)) by:Leftyer
    dt:2026-06-29
*/
type PageResult[T any] struct {
	List  []*T  `json:"list"`
	Total int64 `json:"total"`
}

/* CompareVersion: semver-lite compare, -1 older / 0 equal / 1 newer, missing = 0 by:Leftyer dt:2026-09-21 */
func CompareVersion(cur, latest string) int {
	cp, lp := strings.Split(cur, "."), strings.Split(latest, ".")
	for i := range max(len(cp), len(lp)) {
		cn, ln := 0, 0
		if i < len(cp) {
			cn, _ = strconv.Atoi(cp[i])
		}
		if i < len(lp) {
			ln, _ = strconv.Atoi(lp[i])
		}
		if cn < ln {
			return -1
		}
		if cn > ln {
			return 1
		}
	}
	return 0
}

/* ToString: nil-safe any->string. Stringer impls honored, fallthrough to %v. by:Leftyer dt:2026-10-13 */
func ToString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}

/* SqlQuote: LEGACY string escaper. SUPERSEDED by $N parameterized queries in repo layer.
 * Kept for runHelp/seed scripts only. DO NOT use in new WHERE builders.
 * by:Leftyer dt:2026-10-13 */
func SqlQuote(v any) string { return "'" + strings.ReplaceAll(ToString(v), "'", "''") + "'" }
