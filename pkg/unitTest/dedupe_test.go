/** dedupe_test.go kitutility.UniqueNonEmpty 表驱动测试 by:Leftyer dt:2026-12-22 */

package unitTest

import (
	"fmt"
	"testing"

	"github.com/Leftyer/more-kit/internal/kitutility"
)

/** TestUnit-UniqueNonEmpty 覆盖空切片、全零值、重复项与顺序保持 by:Leftyer dt:2026-12-22 */
func TestUniqueNonEmpty(t *testing.T) {
	fmt.Println(`========== TestUniqueNonEmpty Begin ==========`)
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{`空切片`, nil, []string{}},
		{`全零值`, []string{``, ``, ``}, []string{}},
		{`重复项`, []string{`a`, `a`, `b`, `a`}, []string{`a`, `b`}},
		{`顺序保持`, []string{`c`, ``, `a`, `b`, `a`}, []string{`c`, `a`, `b`}},
	}
	for _, c := range cases {
		got := kitutility.UniqueNonEmpty(c.in, ``)
		if len(got) != len(c.want) {
			t.Fatalf(`%s 长度不符: got %v want %v`, c.name, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf(`%s 第%d项不符: got %v want %v`, c.name, i, got, c.want)
			}
		}
		fmt.Println(`case:=>`, c.name, got)
	}
	fmt.Println(`========== TestUniqueNonEmpty End ==========`)
}
