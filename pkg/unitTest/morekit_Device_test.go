/* morekit_Device_test.go 设备信息与子进程启动用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"runtime"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 断言 GOOS 时用的平台名 */
const deviceOSWindows = `windows`

/* TestUnit-DeviceGetInfo by:Leftyer dt:2024-08-06 */
func TestDeviceGetInfo(t *testing.T) {
	fmt.Println(`========== DeviceGetInfo Begin ==========`)
	info := morekit.DeviceGetInfo()
	if info == nil || info.HostID == `` {
		t.Fatal(`DeviceGetInfo returned nil or empty HostID`)
	}
	fmt.Printf(`DeviceGetInfo:=>%+v`+"\n", info)
	fmt.Println(`========== DeviceGetInfo End ==========`)
}

/* TestBenchmark-DeviceGetInfo by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetInfo(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetInfo Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetInfo()
	}
	fmt.Println(`========== BenchmarkDeviceGetInfo End ==========`)
}

/* TestUnit-DeviceGetId by:Leftyer dt:2024-08-06 */
func TestDeviceGetId(t *testing.T) {
	fmt.Println(`========== DeviceGetId Begin ==========`)
	id := morekit.DeviceGetId()
	if id == `` {
		t.Fatal(`DeviceGetId returned empty`)
	}
	fmt.Printf(`DeviceGetId:=>%s`+"\n", id)
	fmt.Println(`========== DeviceGetId End ==========`)
}

/* TestBenchmark-DeviceGetId by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetId(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetId Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetId()
	}
	fmt.Println(`========== BenchmarkDeviceGetId End ==========`)
}

/* TestUnit-DeviceGetName by:Leftyer dt:2024-08-06 */
func TestDeviceGetName(t *testing.T) {
	fmt.Println(`========== DeviceGetName Begin ==========`)
	name := morekit.DeviceGetName()
	if name == `` {
		t.Fatal(`DeviceGetName returned empty`)
	}
	fmt.Printf(`DeviceGetName:=>%s`+"\n", name)
	fmt.Println(`========== DeviceGetName End ==========`)
}

/* TestBenchmark-DeviceGetName by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetName(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetName Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetName()
	}
	fmt.Println(`========== BenchmarkDeviceGetName End ==========`)
}

/* TestUnit-DeviceGetBootTime by:Leftyer dt:2024-08-06 */
func TestDeviceGetBootTime(t *testing.T) {
	fmt.Println(`========== DeviceGetBootTime Begin ==========`)
	bt := morekit.DeviceGetBootTime()
	if bt == `` {
		t.Fatal(`DeviceGetBootTime returned empty`)
	}
	fmt.Printf(`DeviceGetBootTime:=>%s`+"\n", bt)
	fmt.Println(`========== DeviceGetBootTime End ==========`)
}

/* TestBenchmark-DeviceGetBootTime by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetBootTime(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetBootTime Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetBootTime()
	}
	fmt.Println(`========== BenchmarkDeviceGetBootTime End ==========`)
}

/* TestUnit-DeviceGetBIOSUUID by:Leftyer dt:2024-08-06 */
func TestDeviceGetBIOSUUID(t *testing.T) {
	fmt.Println(`========== DeviceGetBIOSUUID Begin ==========`)
	uuid := morekit.DeviceGetBIOSUUID()
	if uuid == `` {
		t.Fatal(`DeviceGetBIOSUUID returned empty`)
	}
	fmt.Printf(`DeviceGetBIOSUUID:=>%s`+"\n", uuid)
	fmt.Println(`========== DeviceGetBIOSUUID End ==========`)
}

/* TestBenchmark-DeviceGetBIOSUUID by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetBIOSUUID(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetBIOSUUID Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetBIOSUUID()
	}
	fmt.Println(`========== BenchmarkDeviceGetBIOSUUID End ==========`)
}

/* TestUnit-DeviceGetCPUName by:Leftyer dt:2024-08-06 */
func TestDeviceGetCPUName(t *testing.T) {
	fmt.Println(`========== DeviceGetCPUName Begin ==========`)
	name := morekit.DeviceGetCPUName()
	if name == `` {
		t.Fatal(`DeviceGetCPUName returned empty`)
	}
	fmt.Printf(`DeviceGetCPUName:=>%s`+"\n", name)
	fmt.Println(`========== DeviceGetCPUName End ==========`)
}

/* TestBenchmark-DeviceGetCPUName by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetCPUName(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetCPUName Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetCPUName()
	}
	fmt.Println(`========== BenchmarkDeviceGetCPUName End ==========`)
}

/* TestUnit-DeviceGetCPUCores by:Leftyer dt:2024-08-06 */
func TestDeviceGetCPUCores(t *testing.T) {
	fmt.Println(`========== DeviceGetCPUCores Begin ==========`)
	cores := morekit.DeviceGetCPUCores()
	if cores == 0 {
		t.Fatal(`DeviceGetCPUCores returned 0`)
	}
	fmt.Printf(`DeviceGetCPUCores:=>%d`+"\n", cores)
	fmt.Println(`========== DeviceGetCPUCores End ==========`)
}

/* TestBenchmark-DeviceGetCPUCores by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetCPUCores(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetCPUCores Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetCPUCores()
	}
	fmt.Println(`========== BenchmarkDeviceGetCPUCores End ==========`)
}

/* TestUnit-DeviceGetMemoryGB by:Leftyer dt:2024-08-06 */
func TestDeviceGetMemoryGB(t *testing.T) {
	fmt.Println(`========== DeviceGetMemoryGB Begin ==========`)
	gb := morekit.DeviceGetMemoryGB()
	if gb == 0 {
		t.Fatal(`DeviceGetMemoryGB returned 0`)
	}
	fmt.Printf(`DeviceGetMemoryGB:=>%.2f GB`+"\n", gb)
	fmt.Println(`========== DeviceGetMemoryGB End ==========`)
}

/* TestBenchmark-DeviceGetMemoryGB by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetMemoryGB(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetMemoryGB Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetMemoryGB()
	}
	fmt.Println(`========== BenchmarkDeviceGetMemoryGB End ==========`)
}

/* TestUnit-DeviceGetDiskTotalGB by:Leftyer dt:2024-08-06 */
func TestDeviceGetDiskTotalGB(t *testing.T) {
	fmt.Println(`========== DeviceGetDiskTotalGB Begin ==========`)
	gb := morekit.DeviceGetDiskTotalGB()
	if gb == 0 {
		t.Fatal(`DeviceGetDiskTotalGB returned 0`)
	}
	fmt.Printf(`DeviceGetDiskTotalGB:=>%.2f GB`+"\n", gb)
	fmt.Println(`========== DeviceGetDiskTotalGB End ==========`)
}

/* TestBenchmark-DeviceGetDiskTotalGB by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetDiskTotalGB(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetDiskTotalGB Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetDiskTotalGB()
	}
	fmt.Println(`========== BenchmarkDeviceGetDiskTotalGB End ==========`)
}

/* TestUnit-DeviceGetIPList by:Leftyer dt:2024-08-06 */
func TestDeviceGetIPList(t *testing.T) {
	fmt.Println(`========== DeviceGetIPList Begin ==========`)
	list := morekit.DeviceGetIPList()
	if len(list) == 0 {
		t.Fatal(`DeviceGetIPList returned empty`)
	}
	fmt.Printf(`DeviceGetIPList:=>%v`+"\n", list)
	fmt.Println(`========== DeviceGetIPList End ==========`)
}

/* TestBenchmark-DeviceGetIPList by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetIPList(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetIPList Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetIPList()
	}
	fmt.Println(`========== BenchmarkDeviceGetIPList End ==========`)
}

/* TestUnit-DeviceGetMACList by:Leftyer dt:2024-08-06 */
func TestDeviceGetMACList(t *testing.T) {
	fmt.Println(`========== DeviceGetMACList Begin ==========`)
	list := morekit.DeviceGetMACList()
	if len(list) == 0 {
		t.Fatal(`DeviceGetMACList returned empty`)
	}
	fmt.Printf(`DeviceGetMACList:=>%v`+"\n", list)
	fmt.Println(`========== DeviceGetMACList End ==========`)
}

/* TestBenchmark-DeviceGetMACList by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetMACList(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetMACList Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetMACList()
	}
	fmt.Println(`========== BenchmarkDeviceGetMACList End ==========`)
}

/* TestUnit-DeviceGetDefaultIP by:Leftyer dt:2024-08-06 */
func TestDeviceGetDefaultIP(t *testing.T) {
	fmt.Println(`========== DeviceGetDefaultIP Begin ==========`)
	ip := morekit.DeviceGetDefaultIP()
	if ip == `` {
		t.Fatal(`DeviceGetDefaultIP returned empty`)
	}
	fmt.Printf(`DeviceGetDefaultIP:=>%s`+"\n", ip)
	fmt.Println(`========== DeviceGetDefaultIP End ==========`)
}

/* TestBenchmark-DeviceGetDefaultIP by:Leftyer dt:2024-08-06 */
func BenchmarkDeviceGetDefaultIP(b *testing.B) {
	fmt.Println(`========== BenchmarkDeviceGetDefaultIP Begin ==========`)
	for b.Loop() {
		_ = morekit.DeviceGetDefaultIP()
	}
	fmt.Println(`========== BenchmarkDeviceGetDefaultIP End ==========`)
}

/* TestUnit-ProcessStart by:Leftyer dt:2024-08-06 */
func TestProcessStart(t *testing.T) {
	fmt.Println(`========== ProcessStart Begin ==========`)
	var exePath string
	var args []string
	switch runtime.GOOS {
	case deviceOSWindows:
		exePath = `C:\Windows\System32\timeout.exe`
		args = []string{`/t`, `1`}
	default:
		exePath = `/bin/sleep`
		args = []string{`1`}
	}
	if err := morekit.ProcessStart(exePath, args, ``); err != nil {
		t.Fatalf(`ProcessStart failed: %v`, err)
	}
	fmt.Println(`ProcessStart:=>OK`)
	fmt.Println(`========== ProcessStart End ==========`)
}

/* TestBenchmark-ProcessStart by:Leftyer dt:2024-08-06 */
func BenchmarkProcessStart(b *testing.B) {
	fmt.Println(`========== BenchmarkProcessStart Begin ==========`)
	var exePath string
	switch runtime.GOOS {
	case deviceOSWindows:
		exePath = `C:\Windows\System32\timeout.exe`
	default:
		exePath = `/bin/sleep`
	}
	for b.Loop() {
		_ = morekit.ProcessStart(exePath, []string{`0`}, ``)
	}
	fmt.Println(`========== BenchmarkProcessStart End ==========`)
}
