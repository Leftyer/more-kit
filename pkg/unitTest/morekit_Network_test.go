/** morekit_Network_test.go 端口探测与空闲端口分配用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"strconv"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestUnit-NetworkIsPortActivate by:Leftyer dt:2024-08-06 */
func TestNetworkIsPortActivate(t *testing.T) {
	fmt.Println(`========== TestNetworkIsPortActivate Begin ==========`)
	port := 80
	if !morekit.NetworkIsPortActivate(port) {
		fmt.Println(`Port`, strconv.Itoa(int(port)), `is not in use.`)
	} else {
		fmt.Println(`Port`, strconv.Itoa(int(port)), `is already in use.`)
	}
	fmt.Println(`========== TestNetworkIsPortActivate End ==========`)
}

/** TestUnit-NetworkGetFreePort by:Leftyer dt:2024-08-06 */
func TestNetworkGetFreePort(t *testing.T) {
	fmt.Println(`========== TestNetworkGetFreePort Begin ==========`)
	p := morekit.NetworkGetFreePort()
	if p == 0 {
		t.Fatal(`GetFreePort returned 0`)
	}
	fmt.Println(`The current idle port:`, p)
	fmt.Println(`========== TestNetworkGetFreePort End ==========`)
}

/** BenchmarkNetworkGetFreePort by:Leftyer dt:2024-08-06 */
func BenchmarkNetworkGetFreePort(b *testing.B) {
	fmt.Println(`========== BenchmarkNetworkGetFreePort Begin ==========`)
	for b.Loop() {
		_ = morekit.NetworkGetFreePort()
	}
	fmt.Println(`========== BenchmarkNetworkGetFreePort End ==========`)
}
