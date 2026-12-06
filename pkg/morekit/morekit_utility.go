/** morekit_utility.go 通用工具门面（缓存路径、版本比较、值转字符串） by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/** AppData-Path by:Leftyer dt:2024-08-06 */
func AppDataPath(appName string) (string, error) {
	return kitutility.AppDataPath(appName)
}

/** Version-Compare by:Leftyer dt:2024-08-06 */
func VersionCompare(cur, latest string) int {
	return kitutility.CompareVersion(cur, latest)
}

/** Utility-ToString by:Leftyer dt:2024-08-06 任意值转字符串 */
func ToString(v any) string {
	return kitutility.ToString(v)
}

/** Utility-SqlQuote by:Leftyer dt:2024-08-06 SQL 值转义加引号 */
func SqlQuote(v any) string {
	return kitutility.SqlQuote(v)
}
