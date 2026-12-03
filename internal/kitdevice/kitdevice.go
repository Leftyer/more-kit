/* kitdevice.go Device-define by:Leftyer dt:2025-11-01 */

package kitdevice

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	gopsnet "github.com/shirou/gopsutil/v3/net"
)

/* Device-config 原为空配置载体，设备查询已改为无参门面，此处不再保留类型 by:Leftyer dt:2025-11-01 */

/* 字节转 GB 的换算基数，避免 1024 连除在两处重复 */
const bytesPerGB = 1024 * 1024 * 1024

/* Device-get Info-define by:Leftyer dt:2025-11-01 */
func GetDeviceInfo() *host.InfoStat {
	if hostInfo, err := host.Info(); err == nil && hostInfo.HostID != "" {
		return hostInfo
	}
	return nil
}

/* Device-get Id-define by:Leftyer dt:2025-11-01 */
func GetDeviceId() string {
	info := GetDeviceInfo()
	if info == nil {
		return ""
	}
	return info.HostID
}

/* Device-get Name-define by:Leftyer dt:2025-11-01 */
func GetDeviceName() string {
	info := GetDeviceInfo()
	if info == nil {
		return ""
	}
	return info.Hostname
}

/* Device-get BootTime-define by:Leftyer dt:2025-11-01 */
func GetBootTime() time.Time {
	if t, err := host.BootTime(); err == nil {
		return time.Unix(int64(t), 0)
	}
	return time.Time{}
}

/* Device-get BIOS-UUID-define by:Leftyer dt:2025-11-01 */
func GetBIOSUUID() string {
	info := GetDeviceInfo()
	if info == nil {
		return ""
	}
	return info.HostID
}

/* Device-get CPU-Name-define by:Leftyer dt:2025-11-01 */
func GetCPUName() string {
	if cpus, err := cpu.Info(); err == nil && len(cpus) > 0 {
		return cpus[0].ModelName
	}
	return ""
}

/* Device-get CPU-Cores-define by:Leftyer dt:2025-11-01 */
func GetCPUCores() int {
	if cnt, err := cpu.Counts(true); err == nil {
		return cnt
	}
	return 0
}

/* Device-get Memory-GB-define by:Leftyer dt:2025-11-01 */
func GetMemoryGB() float64 {
	if vm, err := mem.VirtualMemory(); err == nil {
		return float64(vm.Total) / bytesPerGB
	}
	return 0
}

/* Device-get Disk-TotalGB-define by:Leftyer dt:2025-11-01 */
func GetDiskTotalGB() float64 {
	if d, err := disk.Usage("/"); err == nil {
		return float64(d.Total) / bytesPerGB
	}
	return 0
}

/* Device-get IP-List-define by:Leftyer dt:2025-11-01 */
func GetIPList() []string {
	var ips []string
	if ifs, err := gopsnet.Interfaces(); err == nil {
		for _, iface := range ifs {
			for _, addr := range iface.Addrs {
				ip, _, err := net.ParseCIDR(addr.Addr)
				if err == nil && !ip.IsLoopback() && ip.To4() != nil {
					ips = append(ips, ip.String())
				}
			}
		}
	}
	return ips
}

/* Device-get MAC-List-define by:Leftyer dt:2025-11-01 */
func GetMACList() []string {
	var macs []string
	if ifs, err := gopsnet.Interfaces(); err == nil {
		for _, iface := range ifs {
			if iface.HardwareAddr != "" {
				macs = append(macs, iface.HardwareAddr)
			}
		}
	}
	return macs
}

/* Device-get Default-IP-define by:Leftyer dt:2025-11-01 */
func GetDefaultIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer func() { _ = conn.Close() }()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return ""
}

/* Device-start external process by:Leftyer dt:2025-11-01 */
func StartProcess(exePath string, args []string, workDir string) error {
	if exePath == "" {
		return fmt.Errorf("executable path is empty")
	}
	if _, err := os.Stat(exePath); os.IsNotExist(err) {
		return fmt.Errorf("executable not found: %s", exePath)
	}
	cmd := exec.Command(exePath, args...)
	if workDir != "" {
		cmd.Dir = workDir
	}
	cmd.SysProcAttr = detachedProcAttr()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start process failed: %w", err)
	}
	return nil
}
