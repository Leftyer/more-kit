/*
 * kitnetwork.go Network-define
 * by:Leftyer
 * dt:2025-11-21
 */
package kitnetwork

import (
	"fmt"
	"net"
)

/* Network-IsPortActivate by:Leftyer dt:2025-11-21 */
func IsPortActivate(port int) bool {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return true
	}
	_ = listener.Close()
	return false
}

/* Network-GetFreePort by:Leftyer dt:2025-11-21 */
func GetFreePort() int {
	ranges := [][2]int{{50000, 60000}, {40000, 49999}, {30000, 39999}, {20000, 29999}, {10000, 19999}, {2000, 9999}}
	for _, rg := range ranges {
		for p := rg[0]; p <= rg[1]; p++ {
			if !IsPortActivate(p) {
				return p
			}
		}
	}
	return 0
}
