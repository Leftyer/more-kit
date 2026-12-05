/* kitdevice_test.go 设备信息去重与标识回退 by:Leftyer dt:2024-08-06 */

package kitdevice

import (
	"reflect"
	"testing"
)

/* TestUniqueNonEmpty 空串剔除、重复按首次出现去重、顺序保持不变 by:Leftyer dt:2024-08-06 */
func TestUniqueNonEmpty(t *testing.T) {
	got := uniqueNonEmpty([]string{"b", "", "a", "b", "a", ""})
	want := []string{"b", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("去重结果错误: %v", got)
	}
	if got := uniqueNonEmpty(nil); len(got) != 0 {
		t.Fatalf("空输入应返回空切片，实际 %v", got)
	}
}

/* TestGetIPListNoDup GetIPList / GetMACList 自身返回结果不得含重复项 by:Leftyer dt:2024-08-06 */
func TestGetIPListNoDup(t *testing.T) {
	for _, list := range [][]string{GetIPList(), GetMACList()} {
		seen := map[string]struct{}{}
		for _, v := range list {
			if _, ok := seen[v]; ok {
				t.Fatalf("存在重复项: %s", v)
			}
			seen[v] = struct{}{}
		}
	}
}

/* TestGetDeviceIdStable 同一台机器多次取值必须一致，且主机名为空时不得空串除非连 MAC 都取不到 by:Leftyer dt:2024-08-06 */
func TestGetDeviceIdStable(t *testing.T) {
	first := GetDeviceId()
	if first == "" {
		t.Skip("本机 HostID / 网卡 MAC 均不可得，跳过")
	}
	if second := GetDeviceId(); second != first {
		t.Fatalf("设备标识不稳定: %s != %s", first, second)
	}
	if GetDeviceName() == "" && GetDeviceInfo() == nil {
		t.Fatalf("GetDeviceInfo 不应在有标识时返回 nil")
	}
}
