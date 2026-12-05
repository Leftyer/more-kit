/* morekit_Utility_test.go 应用目录与版本比较用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 版本号用例的统一期望值 */
const utilityTestVersion = "1.0.0"

/* TestUnit-AppDataPath by:Leftyer dt:2024-08-06 */
func TestAppDataPath(t *testing.T) {
	fmt.Println(`========== TestAppDataPath Begin ==========`)
	app := "Test"
	path, err := morekit.AppDataPath(app)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf(`AppName:=>%s`+"\n", app)
	fmt.Printf(`AppDataPath:=>%s`+"\n", path)
	fmt.Println(`========== TestAppDataPath End ==========`)
}

/* TestBenchmark-AppDataPath by:Leftyer dt:2024-08-06 */
func BenchmarkAppDataPath(b *testing.B) {
	fmt.Println(`========== BenchmarkAppDataPath Begin ==========`)
	app := "benchApp"
	for b.Loop() {
		_, _ = morekit.AppDataPath(app)
	}
	fmt.Println(`========== BenchmarkAppDataPath End ==========`)
}

/* TestCompareVersion 版本比较 by:Leftyer dt:2024-08-06 */
func TestCompareVersion(t *testing.T) {
	fmt.Println(`========== TestCompareVersion Begin ==========`)
	cases := []struct {
		cur, latest string
		want        int
	}{
		{utilityTestVersion, utilityTestVersion, 0},
		{utilityTestVersion, "1.0.1", -1},
		{"1.1.0", "1.0.9", 1},
		{"1.2", "1.2.3", -1},
	}
	for _, c := range cases {
		if got := morekit.VersionCompare(c.cur, c.latest); got != c.want {
			t.Fatalf("CompareVersion(%q,%q)=%d want %d", c.cur, c.latest, got, c.want)
		}
	}
	fmt.Println(`========== TestCompareVersion End ==========`)
}
