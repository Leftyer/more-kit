/** kitutility.go 通用工具、基础实体与分页契约 by:Leftyer dt:2024-08-06 */

package kitutility

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

/** 按操作系统解析配置目录 by:Leftyer dt:2024-08-06 */
func AppDataPath(appName string) (string, error) {
	if appName == `` {
		return ``, fmt.Errorf(`应用名不能为空`)
	}
	/** 应用名会直接拼进配置目录，带分隔符或等于 . / .. 时能跳出 base 把文件写到任意位置 by:Leftyer dt:2024-08-06 */
	if appName == `.` || appName == `..` || strings.ContainsAny(appName, `/\`) {
		return ``, fmt.Errorf(`应用名 %q 非法：不能包含路径分隔符`, appName)
	}
	var base string
	switch runtime.GOOS {
	case `windows`:
		base = os.Getenv(`AppData`)
	case `darwin`:
		base = filepath.Join(os.Getenv(`HOME`), `Library`, `Application Support`)
	default:
		if xdg := os.Getenv(`XDG_CONFIG_HOME`); xdg != `` {
			base = xdg
		} else {
			base = filepath.Join(os.Getenv(`HOME`), `.config`)
		}
	}
	/** 服务账户 / 精简环境里 AppData、HOME 可能为空，此时 Join 出来是相对路径 by:Leftyer dt:2024-08-06 */
	if !filepath.IsAbs(base) {
		fallback, err := os.UserConfigDir()
		if err != nil {
			return ``, fmt.Errorf(`解析配置目录失败: %w`, err)
		}
		base = fallback
	}
	full := filepath.Join(base, appName)
	return full, os.MkdirAll(full, 0o755)
}

/** 统一返回信封；Code 因历史原因用 float64 表示，不要放宽为其他类型 by:Leftyer dt:2024-08-06 */
type APIResult struct {
	Code    float64 `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data"`
}

/** 构造失败返回（约定 Code 为 0） by:Leftyer dt:2024-08-06 */
func Fail(message string) APIResult {
	return APIResult{Code: 0, Message: message}
}

/** 构造成功返回（约定 Code 为 1），与 Fail 成对，避免各处手写结构体字面量 by:Leftyer dt:2026-12-23 */
func OK(message string, data any) APIResult {
	return APIResult{Code: 1, Message: message, Data: data}
}

/** 全部持久化实体的标识根基（22 个仓储文件引用） by:Leftyer dt:2024-08-06 */
type BaseIdEntity struct {
	Id string `db:"id" json:"id"`
}

/** 分页载体，不落库（db:"-"） by:Leftyer dt:2024-08-06 */
type BasePageEntity struct {
	BaseIdEntity
	Page_Index int `db:"-" json:"pageIndex,omitempty"`
	Page_Size  int `db:"-" json:"pageSize,omitempty"`
}

/** 审计字段与查询补齐基类，所有 Sys* 结构体内嵌 IsDeleted 不进 JSON，软删标记不外泄到接口  by:Leftyer dt:2024-08-06 */
type BaseEntity struct {
	BasePageEntity
	CTime     string `db:"ctime" json:"ctime"`
	UTime     string `db:"utime" json:"utime"`
	IsDeleted int    `db:"isdeleted" json:"-"`
	Remark    string `db:"remark" json:"remark"`

	IdIn       []string `db:"-" json:"idIn,omitempty"`
	BeginCTime string   `db:"-" json:"beginCTime,omitempty"`
	EndCTime   string   `db:"-" json:"endCTime,omitempty"`
	SortField  string   `db:"-" json:"sortField,omitempty"`
	SortType   string   `db:"-" json:"sortType,omitempty"`
}

/** 查询结构体的审计字段影子层  by:Leftyer dt:2024-08-06 */
type QueryAuditShadow struct {
	Id     string `db:"-" json:"id,omitempty"`
	CTime  string `db:"-" json:"ctime,omitempty"`
	UTime  string `db:"-" json:"utime,omitempty"`
	Remark string `db:"-" json:"remark,omitempty"`
}

/** [T] 泛型分页返回：List 是指针切片，Total 来自 COUNT(*) by:Leftyer dt:2024-08-06 */
type PageResult[T any] struct {
	List  []*T  `json:"list"`
	Total int64 `json:"total"`
}

/** 轻量版本比较：-1 更旧、0 相同、1 更新，容忍前缀 v 与 -beta 之类后缀 by:Leftyer dt:2024-08-06 */
func CompareVersion(cur, latest string) int {
	cp, lp := versionParts(cur), versionParts(latest)
	for i := range max(len(cp), len(lp)) {
		cn, ln := 0, 0
		if i < len(cp) {
			cn = cp[i]
		}
		if i < len(lp) {
			ln = lp[i]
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

/** 逐段取前导数字：v0.4.29 / 0.4.29 / 0.4.29-beta 都解析成 [0 4 29] by:Leftyer dt:2024-08-06 */
func versionParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimPrefix(v, `v`), `V`)
	raw := strings.Split(v, `.`)
	out := make([]int, len(raw))
	for i, seg := range raw {
		end := 0
		for end < len(seg) && seg[end] >= '0' && seg[end] <= '9' {
			end++
		}
		if end == 0 {
			continue
		}
		n, err := strconv.Atoi(seg[:end])
		if err == nil {
			out[i] = n
		}
	}
	return out
}

/** 任意值转字符串，nil 安全；实现 Stringer 的走其方法，否则回退 %v by:Leftyer dt:2024-08-06 */
func ToString(v any) string {
	if v == nil {
		return ``
	}
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprintf(`%v`, v)
	}
}

/** 导出场景的 SQL 字面量转义（kitexport 拼 INSERT/UPDATE 值用），不得用于 WHERE 构建——条件一律走 $N 参数化；nil 转义为 NULL 而不是空串 by:Leftyer dt:2024-08-06 */
func SqlQuote(v any) string {
	if v == nil {
		return `NULL`
	}
	return `'` + strings.ReplaceAll(ToString(v), `'`, `''`) + `'`
}
