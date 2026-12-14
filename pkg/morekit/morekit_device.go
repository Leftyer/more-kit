/** morekit_device.go 设备信息与进程启动门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitdevice"
	"github.com/shirou/gopsutil/v3/host"
)

/**---------------  设备信息 --------------- by:Leftyer dt:2024-08-06 */

/** Device-GetInfo by:Leftyer dt:2024-08-06 */
func DeviceGetInfo() *host.InfoStat {
	return kitdevice.GetDeviceInfo()
}

/** Device-GetId by:Leftyer dt:2024-08-06 */
func DeviceGetId() string {
	return kitdevice.GetDeviceId()
}

/** Device-GetName by:Leftyer dt:2024-08-06 */
func DeviceGetName() string {
	return kitdevice.GetDeviceName()
}

/** Device-GetBootTime by:Leftyer dt:2024-08-06 */
func DeviceGetBootTime() string {
	return kitdevice.GetBootTime().Format(`2006-01-02 15:04:05`)
}

/** Device-GetBIOSUUID by:Leftyer dt:2024-08-06 */
func DeviceGetBIOSUUID() string {
	return kitdevice.GetBIOSUUID()
}

/** Device-GetCPUName by:Leftyer dt:2024-08-06 */
func DeviceGetCPUName() string {
	return kitdevice.GetCPUName()
}

/** Device-GetCPUCores by:Leftyer dt:2024-08-06 */
func DeviceGetCPUCores() int {
	return kitdevice.GetCPUCores()
}

/** Device-GetMemoryGB by:Leftyer dt:2024-08-06 */
func DeviceGetMemoryGB() float64 {
	return kitdevice.GetMemoryGB()
}

/** Device-GetDiskTotalGB by:Leftyer dt:2024-08-06 */
func DeviceGetDiskTotalGB() float64 {
	return kitdevice.GetDiskTotalGB()
}

/** Device-GetIPList by:Leftyer dt:2024-08-06 */
func DeviceGetIPList() []string {
	return kitdevice.GetIPList()
}

/** Device-GetMACList by:Leftyer dt:2024-08-06 */
func DeviceGetMACList() []string {
	return kitdevice.GetMACList()
}

/** Device-GetDefaultIP by:Leftyer dt:2024-08-06 */
func DeviceGetDefaultIP() string {
	return kitdevice.GetDefaultIP()
}

/** Process-Start by:Leftyer dt:2024-08-06 */
func ProcessStart(exePath string, args []string, workDir string) error {
	return kitdevice.StartProcess(exePath, args, workDir)
}
