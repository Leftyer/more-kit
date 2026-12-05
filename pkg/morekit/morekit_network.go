/* morekit_network.go 本机端口探测门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitnetwork"
)

/*---------------  网络端口 ---------------*/

/* Network-IsPortActivate by:Leftyer dt:2024-08-06 */
func NetworkIsPortActivate(port int) bool {
	return kitnetwork.IsPortActivate(port)
}

/* Network-GetFreePort by:Leftyer dt:2024-08-06 */
func NetworkGetFreePort() int {
	return kitnetwork.GetFreePort()
}
