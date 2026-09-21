/*
 * morekit_Network_test.go Test-define
 * by:Leftyer
 * dt:2025-11-21
 */
package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestUnit-NetworkIsPortActivate by:Leftyer dt:2025-11-21 */
func TestNetworkIsPortActivate(t *testing.T) {
	fmt.Println(`========== TestNetworkIsPortActivate Begin ==========`)
	port := 80
	if !morekit.NetworkIsPortActivate(port) {
		fmt.Printf("Port %d is not in use.\n", port)
	} else {
		fmt.Printf("Port %d is already in use.\n", port)
	}
	fmt.Println(`========== TestNetworkIsPortActivate End ==========`)
}

/* TestUnit-NetworkGetFreePort by:Leftyer dt:2025-11-21 */
func TestNetworkGetFreePort(t *testing.T) {
	fmt.Println(`========== TestNetworkGetFreePort Begin ==========`)
	p := morekit.NetworkGetFreePort()
	if p == 0 {
		t.Fatal("GetFreePort returned 0")
	}
	fmt.Printf("The current idle port: %d\n", p)
	fmt.Println(`========== TestNetworkGetFreePort End ==========`)
}

/* BenchmarkNetworkGetFreePort by:Leftyer dt:2025-11-21 */
func BenchmarkNetworkGetFreePort(b *testing.B) {
	fmt.Println(`========== BenchmarkNetworkGetFreePort Begin ==========`)
	for b.Loop() {
		_ = morekit.NetworkGetFreePort()
	}
	fmt.Println(`========== BenchmarkNetworkGetFreePort End ==========`)
}
