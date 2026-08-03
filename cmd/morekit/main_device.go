/*
 * main_device.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* Device by:Leftyer dt:2025-11-01 */
func runDevice(fs *flag.FlagSet) {
	// 没有任何 flag 时，默认输出 info
	noFlag := fs.NFlag() == 0
	check := func(name string) bool {
		f := fs.Lookup(name)
		if f == nil {
			return false
		}
		if noFlag {
			return name == "info"
		}
		return f.Value.(flag.Getter).Get().(bool)
	}

	if check("id") {
		fmt.Println("Device ID  :", morekit.DeviceGetId())
	}
	if check("name") {
		fmt.Println("Device Name:", morekit.DeviceGetName())
	}
	if check("info") {
		if info := morekit.DeviceGetInfo(); info != nil {
			fmt.Printf("%+v\n", *info)
		}
	}
	if check("boot") {
		fmt.Println("Boot Time  :", morekit.DeviceGetBootTime())
	}
	if check("uuid") {
		fmt.Println("BIOS UUID  :", morekit.DeviceGetBIOSUUID())
	}
	if check("cpu") {
		fmt.Println("CPU Model  :", morekit.DeviceGetCPUName())
	}
	if check("cores") {
		fmt.Println("CPU Cores  :", morekit.DeviceGetCPUCores())
	}
	if check("mem") {
		fmt.Printf("Memory     : %.2f GB\n", morekit.DeviceGetMemoryGB())
	}
	if check("disk") {
		fmt.Printf("Disk Total : %.2f GB\n", morekit.DeviceGetDiskTotalGB())
	}
	if check("ips") {
		fmt.Println("IP List    :", morekit.DeviceGetIPList())
	}
	if check("macs") {
		fmt.Println("MAC List   :", morekit.DeviceGetMACList())
	}
	if check("ip") {
		fmt.Println("Default IP :", morekit.DeviceGetDefaultIP())
	}
}

/* Device-flags by:Leftyer dt:2025-11-01 */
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
}
