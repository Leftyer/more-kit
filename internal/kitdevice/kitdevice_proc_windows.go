//go:build windows

/** kitdevice_proc_windows.go Windows 子进程启动属性 by:Leftyer dt:2024-08-06 */

package kitdevice

import "syscall"

/** detachedProcAttr 隐藏控制台窗口并让子进程独立成组，避免关掉父进程时连带杀掉工具进程 by:Leftyer dt:2024-08-06 */
func detachedProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
