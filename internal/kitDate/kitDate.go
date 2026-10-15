/*
 * kitdate.go Date-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitdate

/* Date-FormatDay by:Leftyer dt:2025-03-10 */
func DateFormatDay(t string) string {
	if t == "" {
		return ""
	}
	if len(t) >= 10 {
		return t[:10]
	}
	return t
}
