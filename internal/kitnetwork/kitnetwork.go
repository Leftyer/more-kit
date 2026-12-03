/* kitnetwork.go 网络端口工具 by:Leftyer dt:2025-11-21 */

package kitnetwork

import (
	"fmt"
	"math/rand/v2"
	"net"
)

/* IsPortActivate 判断本机端口是否已被占用；非法端口按不可用处理 by:Leftyer dt:2026-12-03 */
func IsPortActivate(port int) bool {
	if port <= 0 || port > 65535 {
		return true
	}
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return true
	}
	_ = listener.Close()
	return false
}

/* GetFreePort 在预设端口段内取一个可用端口；每段随机起点，减少并发抢同一端口 by:Leftyer dt:2026-12-03 */
func GetFreePort() int {
	ranges := [][2]int{{50000, 60000}, {40000, 49999}, {30000, 39999}, {20000, 29999}, {10000, 19999}, {2000, 9999}}
	for _, rg := range ranges {
		lo, hi := rg[0], rg[1]
		size := hi - lo + 1
		start := lo + rand.IntN(size)
		for step := 0; step < size; step++ {
			if p := lo + (start-lo+step)%size; !IsPortActivate(p) {
				return p
			}
		}
	}
	return 0
}
