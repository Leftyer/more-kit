/* main_device.go 设备子命令：查询机器与进程信息 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* Device-flags by:Leftyer dt:2024-08-06 */
func defineDeviceFlags(fs *flag.FlagSet) {
	fs.Bool("id", false, "get device HostID")
	fs.Bool("name", false, "get hostname")
	fs.Bool("info", false, "get full host.InfoStat")
	fs.Bool("boot", false, "get boot time")
	fs.Bool("uuid", false, "get BIOS UUID")
	fs.Bool("cpu", false, "get CPU model")
	fs.Bool("cores", false, "get CPU cores")
	fs.Bool("mem", false, "get memory GB")
	fs.Bool("disk", false, "get disk total GB")
	fs.Bool("ips", false, "get IPv4 list")
	fs.Bool("macs", false, "get MAC list")
	fs.Bool("ip", false, "get default outbound IP")
	fs.String("exe", "", "start external executable")
	fs.String("args", "", "arguments for external executable")
	fs.String("dir", "", "working directory for external executable")
}

/* runDevice 分发设备信息查询与外部进程启动 flag by:Leftyer dt:2024-08-06 */
func runDevice(fs *flag.FlagSet) {
	_ = fs.Parse(os.Args[2:])
	/* -exe 与查询类 flag 互斥，优先处理进程启动 */
	if exe := fs.Lookup("exe").Value.String(); exe != "" {
		args := fs.Lookup("args").Value.String()
		dir := fs.Lookup("dir").Value.String()
		var argv []string
		if args != "" {
			argv = splitArgs(args)
		}
		if err := morekit.ProcessStart(exe, argv, dir); err != nil {
			fmt.Fprintf(os.Stderr, "device -exe: %v\n", err)
			os.Exit(1)
		}
		return
	}
	query := func(name string) bool {
		f := fs.Lookup(name)
		return f != nil && f.Value.String() == "true"
	}
	switch {
	case query("id"):
		fmt.Println(morekit.DeviceGetId())
	case query("name"):
		fmt.Println(morekit.DeviceGetName())
	case query("info"):
		fmt.Printf("%+v\n", morekit.DeviceGetInfo())
	case query("boot"):
		fmt.Println(morekit.DeviceGetBootTime())
	case query("uuid"):
		fmt.Println(morekit.DeviceGetBIOSUUID())
	case query("cpu"):
		fmt.Println(morekit.DeviceGetCPUName())
	case query("cores"):
		fmt.Println(morekit.DeviceGetCPUCores())
	case query("mem"):
		fmt.Printf("%.2f GB\n", morekit.DeviceGetMemoryGB())
	case query("disk"):
		fmt.Printf("%.2f GB\n", morekit.DeviceGetDiskTotalGB())
	case query("ips"):
		for _, ip := range morekit.DeviceGetIPList() {
			fmt.Println(ip)
		}
	case query("macs"):
		for _, mac := range morekit.DeviceGetMACList() {
			fmt.Println(mac)
		}
	case query("ip"):
		fmt.Println(morekit.DeviceGetDefaultIP())
	default:
		fmt.Println("device: need one of -id/-name/-info/-boot/-uuid/-cpu/-cores/-mem/-disk/-ips/-macs/-ip or -exe")
	}
}

/* splitArgs 按空白切分命令行参数串 by:Leftyer dt:2024-08-06 */
func splitArgs(s string) []string {
	return strings.Fields(s)
}
