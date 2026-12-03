/* kitutility.go 通用工具、基础实体与分页契约 by:Leftyer dt:2025-11-01 */

package kitutility

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

/* AppDataPath 按操作系统解析配置目录（Win 用 AppData，Darwin 用 Library/AS，Linux 用 XDG 或 ~/.config） by:Leftyer dt:2025-03-10 */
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

/* APIResult 统一返回信封；Code 因历史原因用 float64 表示，不要放宽为其他类型 by:Leftyer dt:2025-11-01 */
type APIResult struct {
	Code    float64 `json:"code"`
	Message string  `json:"message"`
	Data    any     `json:"data"`
}

/* Fail 构造失败返回（约定 Code 为 0） by:Leftyer dt:2026-10-15 */
func Fail(message string) APIResult {
	return APIResult{Code: 0, Message: message}
}

/* BaseIdEntity 全部持久化实体的标识根基（22 个仓储文件引用） by:Leftyer dt:2026-06-29 */
type BaseIdEntity struct {
	Id string `db:"id" json:"id"`
}

/* BasePageEntity 分页载体，不落库（db:"-"） by:Leftyer dt:2026-06-29 */
type BasePageEntity struct {
	BaseIdEntity
	Page_Index int `db:"-" json:"pageIndex,omitempty"`
	Page_Size  int `db:"-" json:"pageSize,omitempty"`
}

/* BaseEntity 审计字段与查询补齐基类，所有 Sys* 结构体内嵌
 * IsDeleted 不进 JSON，软删标记不外泄到接口
 * IdIn/BeginCTime/EndCTime/SortField/SortType 是 BuildWhere() 取参来源
 * by:Leftyer dt:2026-06-29 */
type BaseEntity struct {
	BasePageEntity
	CTime     string `db:"ctime" json:"ctime"`
	UTime     string `db:"utime" json:"utime"`
	IsDeleted int    `db:"isdeleted" json:"-"`
	Remark    string `db:"remark" json:"remark"`

	/* --- 仅查询用的补齐槽位，永不落库 --- */
	IdIn       []string `db:"-" json:"idIn,omitempty"`
	BeginCTime string   `db:"-" json:"beginCTime,omitempty"`
	EndCTime   string   `db:"-" json:"endCTime,omitempty"`
	SortField  string   `db:"-" json:"sortField,omitempty"`
	SortType   string   `db:"-" json:"sortType,omitempty"`
}

/*
 * QueryAuditShadow 查询结构体的审计字段影子层
 * 重声明 Id/CTime/UTime/Remark 并带 omitempty，让 Wails 绑定把它们生成为可选（?）
 * 调用方只传自己要过滤的字段即可（如 { title: kw }），不必拼完整零值 DTO
 * json 反序列化与 copier 都先命中外层影子字段，映射器 Query->Dto 按字段名拷
 * 仓储层 WHERE 语义不变：零值即不过滤
 * by:Leftyer dt:2026-11-19
 */
type QueryAuditShadow struct {
	Id     string `db:"-" json:"id,omitempty"`
	CTime  string `db:"-" json:"ctime,omitempty"`
	UTime  string `db:"-" json:"utime,omitempty"`
	Remark string `db:"-" json:"remark,omitempty"`
}

/*
 * PageResult[T] 泛型分页返回：List 是指针切片，Total 来自 COUNT(*)
 * by:Leftyer dt:2026-06-29
 */
type PageResult[T any] struct {
	List  []*T  `json:"list"`
	Total int64 `json:"total"`
}

/* CompareVersion 轻量版本比较：-1 更旧、0 相同、1 更新，缺失段按 0 处理 by:Leftyer dt:2026-09-21 */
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

/* ToString 任意值转字符串，nil 安全；实现 Stringer 的走其方法，否则回退 %v by:Leftyer dt:2026-10-13 */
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

/* SqlQuote 历史字符串转义工具，已被仓储层的 $N 参数化查询取代
 * 仅为 runHelp/种子脚本保留，新的 WHERE 构建禁止使用
 * by:Leftyer dt:2026-10-13 */
func SqlQuote(v any) string { return "'" + strings.ReplaceAll(ToString(v), "'", "''") + "'" }
