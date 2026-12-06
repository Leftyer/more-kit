/** main.go 命令行入口 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
)

/** 子命令名同时作为 cmds 的 key 与 switch 分支 by:Leftyer dt:2024-08-06 */
const (
	cmdNameVersion = `version`
	cmdNameHelp    = `help`
)

/** cmdSpec 把 FlagSet 与 handler 绑在一起  by:Leftyer dt:2024-08-06 */
type cmdSpec struct {
	fs  *flag.FlagSet
	run func(*flag.FlagSet)
}

/** cmds CLI 子命令注册表 by:Leftyer dt:2024-08-06 */
var cmds = map[string]cmdSpec{
	`device`:     {flag.NewFlagSet(`device`, flag.ExitOnError), runDevice},
	`folder`:     {flag.NewFlagSet(`folder`, flag.ExitOnError), runFolder},
	`file`:       {flag.NewFlagSet(`file`, flag.ExitOnError), runFile},
	`json`:       {flag.NewFlagSet(`json`, flag.ExitOnError), runJson},
	`gob`:        {flag.NewFlagSet(`gob`, flag.ExitOnError), runGob},
	`encryption`: {flag.NewFlagSet(`encryption`, flag.ExitOnError), runEncryption},
	`utility`:    {flag.NewFlagSet(`utility`, flag.ExitOnError), runUtility},
	`date`:       {flag.NewFlagSet(`date`, flag.ExitOnError), runDate},
	`mapper`:     {flag.NewFlagSet(`mapper`, flag.ExitOnError), runMapper},
	`repository`: {flag.NewFlagSet(`repository`, flag.ExitOnError), runRepository},
	`kitrepo`:    {flag.NewFlagSet(`kitrepo`, flag.ExitOnError), runKitRepo},
}

/** init 为 device 与 mapper 子命令注册各自 flag by:Leftyer dt:2024-08-06 */
func init() {
	defineDeviceFlags(cmds[`device`].fs)
	defineMapperFlags(cmds[`mapper`].fs)
}

/** main 执行 run 并以返回码退出 by:Leftyer dt:2024-08-06 */
func main() {
	os.Exit(run())
}

/** run 承载子命令分发与退出码，panic 在此转成带堆栈的 stderr 输出与退出码 2 by:Leftyer dt:2024-08-06 */
func run() (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, `命令执行 panic:`, r)
			fmt.Fprint(os.Stderr, string(debug.Stack()))
			code = 2
		}
	}()
	if len(os.Args) < 2 {
		runHelp(nil)
		return
	}
	first := os.Args[1]
	switch first {
	case `-h`, `-help`, cmdNameHelp:
		runHelp(nil)
		return
	case `-v`, `-version`, cmdNameVersion:
		runVersion(nil)
		return
	}

	cmd, ok := cmds[first]
	if !ok {
		fmt.Println(`unknown command:`, first)
		return 1
	}
	cmd.run(cmd.fs)
	return 0
}

/** boolFlag:解析布尔标志；如果没有显式的标志，只有 name==def 为真时才成立 by:Leftyer dt:2024-08-06 */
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
