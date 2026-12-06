/** morekit_Date_test.go 日期格式化用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** 测试固定日期，避免用 time.Now 造成跨天断言漂移 by:Leftyer dt:2024-08-06 */
const dateTestDay = `2024-08-06`

/** TestUnit-DateFormatDay by:Leftyer dt:2024-08-06 */
func TestDateFormatDay(t *testing.T) {
	fmt.Println(`========== TestDateFormatDay Begin ==========`)
	cases := []struct{ in, want string }{
		{``, ``},
		{`2024-08-06T14:23:45Z`, dateTestDay},
		{dateTestDay, dateTestDay},
		{`2024-08`, `2024-08`},
	}
	for _, c := range cases {
		got := morekit.DateFormatDay(c.in)
		fmt.Println(`Input:=>`+c.in, `Output:=>`+got)
		if got != c.want {
			t.Fatalf(`want %q, got %q`, c.want, got)
		}
	}
	fmt.Println(`========== TestDateFormatDay End ==========`)
}

/** TestBenchmark-DateFormatDay by:Leftyer dt:2024-08-06 */
func BenchmarkDateFormatDay(b *testing.B) {
	fmt.Println(`========== BenchmarkDateFormatDay Begin ==========`)
	in := `2024-08-06T15:04:05.999999999Z`
	for b.Loop() {
		_ = morekit.DateFormatDay(in)
	}
	fmt.Println(`========== BenchmarkDateFormatDay End ==========`)
}
