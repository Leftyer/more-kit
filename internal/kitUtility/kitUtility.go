/*
 * kitUtility.go Utility-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitUtility

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

/* AppData-Path by:Leftyer dt:2025-03-10 */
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
	return full, os.MkdirAll(full, 0755)
}

/* 响应结构体 by:Leftyer dt:2025-03-10 */
type APIResult struct {
	Code    float64 `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data"`
}

/** Id实体 by:Leftyer dt: 2026-06-29 */
type BaseIdEntity struct {
	Id string `db:"id" json:"id"`
}

/** 分页实体 by:Leftyer dt: 2026-06-29 */
type BasePageEntity struct {
	BaseIdEntity
	Page_Index int `db:"-" json:"pageIndex,omitempty"`
	Page_Size  int `db:"-" json:"pageSize,omitempty"`
}

/** 基类实体 by:Leftyer dt: 2026-06-29 */
type BaseEntity struct {
	BasePageEntity
	CTime     string `db:"ctime" json:"ctime"`
	UTime     string `db:"utime" json:"utime"`
	IsDeleted int    `db:"isdeleted" json:"-"`
	Remark    string `db:"remark" json:"remark"`
}

/** 分页返回 by:Leftyer dt: 2026-06-29 */
type PageResult[T any] struct {
	List  []*T  `json:"list"`
	Total int64 `json:"total"`
}

/* Utility-CompareVersion by:Leftyer dt:2026-09-21
 * 版本号比较：-1=cur 较旧 0=相同 1=cur 较新，缺省段按 0 处理 */
func CompareVersion(cur, latest string) int {
	cp, lp := strings.Split(cur, "."), strings.Split(latest, ".")
	for i := 0; i < len(cp) || i < len(lp); i++ {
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
