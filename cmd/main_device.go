/** main_device.go 设备子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** 设备信息 by:Leftyer dt:2024-08-06 */
func defineDeviceFlags(fs *flag.FlagSet) {
	fs.Bool(`id`, false, `get device HostID`)
	fs.Bool(`name`, false, `get hostname`)
	fs.Bool(`info`, false, `get full host.InfoStat`)
	fs.Bool(`boot`, false, `get boot time`)
	fs.Bool(`uuid`, false, `get BIOS UUID`)
	fs.Bool(`cpu`, false, `get CPU model`)
	fs.Bool(`cores`, false, `get CPU cores`)
	fs.Bool(`mem`, false, `get memory GB`)
	fs.Bool(`disk`, false, `get disk total GB`)
	fs.Bool(`ips`, false, `get IPv4 list`)
	fs.Bool(`macs`, false, `get MAC list`)
	fs.Bool(`ip`, false, `get default outbound IP`)
	fs.String(`exe`, ``, `start external executable`)
	fs.String(`args`, ``, `arguments for external executable`)
	fs.String(`dir`, ``, `working directory for external executable`)
}

/** 设备 by:Leftyer dt:2024-08-06 */
func runDevice(fs *flag.FlagSet) {
	_ = fs.Parse(os.Args[2:])
	if exe := fs.Lookup(`exe`).Value.String(); exe != `` {
		args := fs.Lookup(`args`).Value.String()
		dir := fs.Lookup(`dir`).Value.String()
		var argv []string
		if args != `` {
			argv = splitArgs(args)
		}
		if err := morekit.ProcessStart(exe, argv, dir); err != nil {
			fmt.Fprintln(os.Stderr, `device -exe:`, err)
			os.Exit(1)
		}
		return
	}
	query := func(name string) bool {
		f := fs.Lookup(name)
		return f != nil && f.Value.String() == `true`
	}
	switch {
	case query(`id`):
		fmt.Println(morekit.DeviceGetId())
	case query(`name`):
		fmt.Println(morekit.DeviceGetName())
	case query(`info`):
		fmt.Println(morekit.DeviceGetInfo())
	case query(`boot`):
		fmt.Println(morekit.DeviceGetBootTime())
	case query(`uuid`):
		fmt.Println(morekit.DeviceGetBIOSUUID())
	case query(`cpu`):
		fmt.Println(morekit.DeviceGetCPUName())
	case query(`cores`):
		fmt.Println(morekit.DeviceGetCPUCores())
	case query(`mem`):
		fmt.Println(fmt.Sprintf(`%.2f`, morekit.DeviceGetMemoryGB()), `GB`)
	case query(`disk`):
		fmt.Println(fmt.Sprintf(`%.2f`, morekit.DeviceGetDiskTotalGB()), `GB`)
	case query(`ips`):
		for _, ip := range morekit.DeviceGetIPList() {
			fmt.Println(ip)
		}
	case query(`macs`):
		for _, mac := range morekit.DeviceGetMACList() {
			fmt.Println(mac)
		}
	case query(`ip`):
		fmt.Println(morekit.DeviceGetDefaultIP())
	default:
		fmt.Println(`device: need one of -id/-name/-info/-boot/-uuid/-cpu/-cores/-mem/-disk/-ips/-macs/-ip or -exe`)
	}
}

/** splitArgs 按空白切分命令行参数串 by:Leftyer dt:2024-08-06 */
func splitArgs(s string) []string {
	return strings.Fields(s)
}
