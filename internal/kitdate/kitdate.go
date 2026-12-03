/* kitdate.go 日期处理 by:Leftyer dt:2025-11-01 */

package kitdate

/* DateFormatDay 时间字符串取日期部分（yyyy-MM-dd） by:Leftyer dt:2025-03-10 */
func DateFormatDay(t string) string {
	if t == "" {
		return ""
	}
	if len(t) >= 10 {
		return t[:10]
	}
	return t
}
