/*
 * main_device.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"
	"os"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* Device by:Leftyer dt:2025-11-01 */
func runDevice(fs *flag.FlagSet) {
	fs.Parse(os.Args[2:])
	if boolFlag(fs, "id", "info") {
		fmt.Println("Device ID  :", morekit.DeviceGetId())
	}
	if boolFlag(fs, "name", "info") {
		fmt.Println("Device Name:", morekit.DeviceGetName())
	}
	if boolFlag(fs, "info", "info") {
		if info := morekit.DeviceGetInfo(); info != nil {
			fmt.Printf("%+v\n", *info)
		}
	}
	if boolFlag(fs, "boot", "info") {
		fmt.Println("Boot Time  :", morekit.DeviceGetBootTime())
	}
	if boolFlag(fs, "uuid", "info") {
		fmt.Println("BIOS UUID  :", morekit.DeviceGetBIOSUUID())
	}
	if boolFlag(fs, "cpu", "info") {
		fmt.Println("CPU Model  :", morekit.DeviceGetCPUName())
	}
	if boolFlag(fs, "cores", "info") {
		fmt.Println("CPU Cores  :", morekit.DeviceGetCPUCores())
	}
	if boolFlag(fs, "mem", "info") {
		fmt.Printf("Memory     : %.2f GB\n", morekit.DeviceGetMemoryGB())
	}
	if boolFlag(fs, "disk", "info") {
		fmt.Printf("Disk Total : %.2f GB\n", morekit.DeviceGetDiskTotalGB())
	}
	if boolFlag(fs, "ips", "info") {
		fmt.Println("IP List    :", morekit.DeviceGetIPList())
	}
	if boolFlag(fs, "macs", "info") {
		fmt.Println("MAC List   :", morekit.DeviceGetMACList())
	}
	if boolFlag(fs, "ip", "info") {
		fmt.Println("Default IP :", morekit.DeviceGetDefaultIP())
	}
	if exePath := stringFlag(fs, "exe"); exePath != "" {
		var args []string
		if v := stringFlag(fs, "args"); v != "" {
			args = []string{v}
		}
		workDir := stringFlag(fs, "dir")
		if err := morekit.ProcessStart(exePath, args, workDir); err != nil {
			fmt.Printf("Start process failed: %v\n", err)
		} else {
			fmt.Printf("Process started: %s %v (workDir=%s)\n", exePath, args, workDir)
		}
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
	fs.String("exe", "", "start external executable")
	fs.String("args", "", "arguments for external executable")
	fs.String("dir", "", "working directory for external executable")
}
