//go:build !windows

/* kitdevice_proc_other.go 非 Windows 子进程启动属性占位 by:Leftyer dt:2026-11-16 */

package kitdevice

import "syscall"

/*
detachedProcAttr 非 Windows 平台没有 HideWindow 概念，返回 nil 表示用系统默认属性；

	必须与 kitdevice_proc_windows.go 成对存在，否则 GOOS=linux go build 失败
*/
func detachedProcAttr() *syscall.SysProcAttr {
	return nil
}
