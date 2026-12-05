/* kitdevice.go 本机设备信息（CPU/内存/磁盘/网卡） by:Leftyer dt:2024-08-06 */

package kitdevice

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	gopsnet "github.com/shirou/gopsutil/v3/net"
)

/* Device-config 原为空配置载体，设备查询已改为无参门面，此处不再保留类型 by:Leftyer dt:2024-08-06 */

/* 字节转 GB 的换算基数，避免 1024 连除在两处重复 */
const bytesPerGB = 1024 * 1024 * 1024

/* GetDeviceInfo 取主机完整信息；HostID 为空也照样返回，主机名等字段仍有价值 by:Leftyer dt:2024-08-06 */
func GetDeviceInfo() *host.InfoStat {
	if hostInfo, err := host.Info(); err == nil {
		return hostInfo
	}
	return nil
}

/* GetDeviceId 取设备唯一标识；容器/精简系统里 HostID 可能为空，回退到主机名与网卡 MAC 的稳定摘要 by:Leftyer dt:2024-08-06 */
func GetDeviceId() string {
	if info := GetDeviceInfo(); info != nil && info.HostID != "" {
		return info.HostID
	}
	seed := GetDeviceName() + "|" + strings.Join(GetMACList(), ",")
	if seed == "|" {
		return ""
	}
	sum := sha256.Sum256([]byte("morekit-device|" + seed))
	return hex.EncodeToString(sum[:16])
}

/* GetDeviceName 取主机名 by:Leftyer dt:2024-08-06 */
func GetDeviceName() string {
	info := GetDeviceInfo()
	if info == nil {
		return ""
	}
	return info.Hostname
}

/* GetBootTime 取开机时间 by:Leftyer dt:2024-08-06 */
func GetBootTime() time.Time {
	if t, err := host.BootTime(); err == nil {
		return time.Unix(int64(t), 0)
	}
	return time.Time{}
}

/* GetBIOSUUID 取 BIOS UUID by:Leftyer dt:2024-08-06 */
func GetBIOSUUID() string {
	info := GetDeviceInfo()
	if info == nil {
		return ""
	}
	return info.HostID
}

/* GetCPUName 取 CPU 型号 by:Leftyer dt:2024-08-06 */
func GetCPUName() string {
	if cpus, err := cpu.Info(); err == nil && len(cpus) > 0 {
		return cpus[0].ModelName
	}
	return ""
}

/* GetCPUCores 取物理核心数 by:Leftyer dt:2024-08-06 */
func GetCPUCores() int {
	if cnt, err := cpu.Counts(true); err == nil {
		return cnt
	}
	return 0
}

/* GetMemoryGB 取物理内存（GB） by:Leftyer dt:2024-08-06 */
func GetMemoryGB() float64 {
	if vm, err := mem.VirtualMemory(); err == nil {
		return float64(vm.Total) / bytesPerGB
	}
	return 0
}

/* GetDiskTotalGB 取磁盘总容量（GB）；Windows 取系统盘，其他平台取根分区 by:Leftyer dt:2024-08-06 */
func GetDiskTotalGB() float64 {
	if d, err := disk.Usage(diskRoot()); err == nil {
		return float64(d.Total) / bytesPerGB
	}
	return 0
}

/* diskRoot Windows 下 "/" 会落到当前工作目录所在盘（程序装在 D 盘就统计 D 盘），这里显式取系统盘 by:Leftyer dt:2024-08-06 */
func diskRoot() string {
	if root := os.Getenv("SystemDrive"); root != "" {
		return root + `\`
	}
	return "/"
}

/* GetIPList 取本机全部 IPv4 地址；同一地址可能出现在多张网卡上，按首次出现去重 by:Leftyer dt:2024-08-06 */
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
	return uniqueNonEmpty(ips)
}

/* GetMACList 取本机有效网卡 MAC 地址；虚拟网卡会重复同一地址，去重后顺序稳定 by:Leftyer dt:2024-08-06 */
func GetMACList() []string {
	var macs []string
	if ifs, err := gopsnet.Interfaces(); err == nil {
		for _, iface := range ifs {
			if iface.HardwareAddr != "" {
				macs = append(macs, iface.HardwareAddr)
			}
		}
	}
	return uniqueNonEmpty(macs)
}

/* uniqueNonEmpty 去掉空串并按首次出现顺序去重，设备列表直接下发给前端展示 by:Leftyer dt:2024-08-06 */
func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

/* GetDefaultIP 取默认出口网卡 IP；完全离线时回退首个非环回 IPv4，避免返回空串 by:Leftyer dt:2024-08-06 */
func GetDefaultIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		if ips := GetIPList(); len(ips) > 0 {
			return ips[0]
		}
		return ""
	}
	defer func() { _ = conn.Close() }()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return ""
}

/* StartProcess 启动外部进程并挂到指定工作目录 by:Leftyer dt:2024-08-06 */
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
	/* 本函数只负责拉起，不 Wait；必须 Release 掉句柄，否则每次调用泄漏一个进程句柄 */
	return cmd.Process.Release()
}
