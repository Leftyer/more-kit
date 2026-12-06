/** kitdevice_info_test.go 设备信息去重与标识稳定性 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitdevice"
)

/** TestKitDeviceListNoDup IP / MAC 列表不得含重复项 by:Leftyer dt:2024-08-06 */
func TestKitDeviceListNoDup(t *testing.T) {
	for _, list := range [][]string{kitdevice.GetIPList(), kitdevice.GetMACList()} {
		seen := make(map[string]struct{}, len(list))
		for _, v := range list {
			if _, ok := seen[v]; ok {
				t.Fatalf(`存在重复项: %s`, v)
			}
			seen[v] = struct{}{}
		}
	}
}

/** TestKitDeviceIDStable 同一台机器多次取标识必须一致 by:Leftyer dt:2024-08-06 */
func TestKitDeviceIDStable(t *testing.T) {
	first := kitdevice.GetDeviceId()
	if first == `` {
		t.Skip(`本机 HostID 与 MAC 均不可得`)
	}
	if second := kitdevice.GetDeviceId(); second != first {
		t.Fatalf(`设备标识不稳定: %s != %s`, first, second)
	}
	if kitdevice.GetDeviceName() == `` && kitdevice.GetDeviceInfo() == nil {
		t.Fatal(`有标识时 GetDeviceInfo 不应返回 nil`)
	}
}
