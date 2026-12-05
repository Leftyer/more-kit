/* main.go 命令行入口：子命令注册、分发与退出码 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
)

/* 子命令名同时作为 cmds 的 key 与 switch 分支，handler 与 FlagSet 绑在同一条记录里，避免两张 map 的 key 漂移 */
const (
	cmdNameVersion = "version"
	cmdNameHelp    = "help"
)

/* cmdSpec 把 FlagSet 与 handler 绑在一起，杜绝「注册了 handler 却漏了旗标集」的不可达分支 */
type cmdSpec struct {
	fs  *flag.FlagSet
	run func(*flag.FlagSet)
}

var cmds = map[string]cmdSpec{
	"device":     {flag.NewFlagSet("device", flag.ExitOnError), runDevice},
	"folder":     {flag.NewFlagSet("folder", flag.ExitOnError), runFolder},
	"file":       {flag.NewFlagSet("file", flag.ExitOnError), runFile},
	"json":       {flag.NewFlagSet("json", flag.ExitOnError), runJson},
	"gob":        {flag.NewFlagSet("gob", flag.ExitOnError), runGob},
	"encryption": {flag.NewFlagSet("encryption", flag.ExitOnError), runEncryption},
	"utility":    {flag.NewFlagSet("utility", flag.ExitOnError), runUtility},
	"date":       {flag.NewFlagSet("date", flag.ExitOnError), runDate},
	"mapper":     {flag.NewFlagSet("mapper", flag.ExitOnError), runMapper},
	"repository": {flag.NewFlagSet("repository", flag.ExitOnError), runRepository},
	"kitrepo":    {flag.NewFlagSet("kitrepo", flag.ExitOnError), runKitRepo},
}

/* init 为 device 与 mapper 子命令注册各自 flag by:Leftyer dt:2024-08-06 */
func init() {
	defineDeviceFlags(cmds["device"].fs)
	defineMapperFlags(cmds["mapper"].fs)
}

/* main 执行 run 并以返回码退出 by:Leftyer dt:2024-08-06 */
func main() {
	os.Exit(run())
}

/* run 承载子命令分发与退出码，panic 在此转成带堆栈的 stderr 输出与退出码 2 by:Leftyer dt:2024-08-06 */
func run() (code int) {
	/* 子命令 handler 的 panic 必须落到带堆栈的 stderr
	   并退出非零码，否则进程静默崩溃无日志可查 */
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "命令执行 panic: %v\n%s", r, debug.Stack())
			code = 2
		}
	}()
	if len(os.Args) < 2 {
		runHelp(nil)
		return
	}
	first := os.Args[1]
	switch first {
	case "-h", "-help", cmdNameHelp:
		runHelp(nil)
		return
	case "-v", "-version", cmdNameVersion:
		runVersion(nil)
		return
	}

	cmd, ok := cmds[first]
	if !ok {
		fmt.Printf("unknown command: %s\n", first)
		return 1
	}
	cmd.run(cmd.fs)
	return 0
}

/* boolFlag: parse a bool flag; with no explicit flags only name==def is true by:Leftyer dt:2024-08-06 */
func boolFlag(fs *flag.FlagSet, name, def string) bool {
	f := fs.Lookup(name)
	if f == nil {
		return false
	}
	if fs.NFlag() == 0 {
		return name == def
	}
	return f.Value.(flag.Getter).Get().(bool)
}
