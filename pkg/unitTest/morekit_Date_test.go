/* morekit_Date_test.go Test-define by:Leftyer dt:2025-11-01 */

package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 测试固定日期，避免用 time.Now 造成跨天断言漂移 */
const dateTestDay = "2025-11-18"

/* TestUnit-DateFormatDay by:Leftyer dt:2025-11-01 */
func TestDateFormatDay(t *testing.T) {
	fmt.Println(`========== TestDateFormatDay Begin ==========`)
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"2025-11-18T14:23:45Z", dateTestDay},
		{dateTestDay, dateTestDay},
		{"2025-11", "2025-11"},
	}
	for _, c := range cases {
		got := morekit.DateFormatDay(c.in)
		fmt.Printf(`Input:=>%s Output:=>%s`+"\n", c.in, got)
		if got != c.want {
			t.Fatalf("want %q, got %q", c.want, got)
		}
	}
	fmt.Println(`========== TestDateFormatDay End ==========`)
}

/* TestBenchmark-DateFormatDay by:Leftyer dt:2025-11-01 */
func BenchmarkDateFormatDay(b *testing.B) {
	fmt.Println(`========== BenchmarkDateFormatDay Begin ==========`)
	in := "2025-11-18T15:04:05.999999999Z"
	for b.Loop() {
		_ = morekit.DateFormatDay(in)
	}
	fmt.Println(`========== BenchmarkDateFormatDay End ==========`)
}
