/* main.go main-difine by:Leftyer dt:2025-11-01 */

package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/debug"
)

/* 子命令名同时作为 cmds/handlers 的 key 与 switch 分支，写错会导致命令不可达 */
const (
	cmdNameVersion = "version"
	cmdNameHelp    = "help"
)

var cmds = map[string]*flag.FlagSet{
	cmdNameVersion: flag.NewFlagSet(cmdNameVersion, flag.ExitOnError),
	cmdNameHelp:    flag.NewFlagSet(cmdNameHelp, flag.ExitOnError),
	"device":       flag.NewFlagSet("device", flag.ExitOnError),
	"comp":         flag.NewFlagSet("comp", flag.ExitOnError),
	"folder":       flag.NewFlagSet("folder", flag.ExitOnError),
	"file":         flag.NewFlagSet("file", flag.ExitOnError),
	"json":         flag.NewFlagSet("json", flag.ExitOnError),
	"gob":          flag.NewFlagSet("gob", flag.ExitOnError),
	"encryption":   flag.NewFlagSet("encryption", flag.ExitOnError),
	"utility":      flag.NewFlagSet("utility", flag.ExitOnError),
	"date":         flag.NewFlagSet("date", flag.ExitOnError),
	"mapper":       flag.NewFlagSet("mapper", flag.ExitOnError),
	"repository":   flag.NewFlagSet("repository", flag.ExitOnError),
	"kitrepo":      flag.NewFlagSet("kitrepo", flag.ExitOnError),
}

var handlers = map[string]func(*flag.FlagSet){
	cmdNameVersion: runVersion,
	cmdNameHelp:    runHelp,
	"folder":       runFolder,
	"file":         runFile,
	"json":         runJson,
	"gob":          runGob,
	"encryption":   runEncryption,
	"utility":      runUtility,
	"date":         runDate,
	"mapper":       runMapper,
	"repository":   runRepository,
	"kitrepo":      runKitRepo,
}

func init() {
	defineDeviceFlags(cmds["device"])
	defineMapperFlags(cmds["mapper"])
}

func main() {
	os.Exit(run())
}

/* run 承载子命令分发与退出码，panic 在此转成带堆栈的 stderr 输出与退出码 2 dt:2026-11-16 */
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
	if h, ok := handlers[first]; ok {
		h(cmd)
	}
	return 0
}

/* boolFlag: parse a bool flag; with no explicit flags only name==def is true by:Leftyer dt:2026-09-21 */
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
