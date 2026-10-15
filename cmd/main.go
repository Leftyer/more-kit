/*
 * main.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"
	"os"
)

var cmds = map[string]*flag.FlagSet{
	"version":    flag.NewFlagSet("version", flag.ExitOnError),
	"help":       flag.NewFlagSet("help", flag.ExitOnError),
	"device":     flag.NewFlagSet("device", flag.ExitOnError),
	"comp":       flag.NewFlagSet("comp", flag.ExitOnError),
	"folder":     flag.NewFlagSet("folder", flag.ExitOnError),
	"file":       flag.NewFlagSet("file", flag.ExitOnError),
	"json":       flag.NewFlagSet("json", flag.ExitOnError),
	"gob":        flag.NewFlagSet("gob", flag.ExitOnError),
	"encryption": flag.NewFlagSet("encryption", flag.ExitOnError),
	"utility":    flag.NewFlagSet("utility", flag.ExitOnError),
	"date":       flag.NewFlagSet("date", flag.ExitOnError),
	"mapper":     flag.NewFlagSet("mapper", flag.ExitOnError),
	"repository": flag.NewFlagSet("repository", flag.ExitOnError),
	"kitrepo":    flag.NewFlagSet("kitrepo", flag.ExitOnError),
}

var handlers = map[string]func(*flag.FlagSet){
	"version":    runVersion,
	"help":       runHelp,
	"folder":     runFolder,
	"file":       runFile,
	"json":       runJson,
	"gob":        runGob,
	"encryption": runEncryption,
	"utility":    runUtility,
	"date":       runDate,
	"mapper":     runMapper,
	"repository": runRepository,
	"kitrepo":    runKitRepo,
}

func init() {
	defineDeviceFlags(cmds["device"])
	defineMapperFlags(cmds["mapper"])
}

func main() {
	if len(os.Args) < 2 {
		runHelp(nil)
		return
	}
	first := os.Args[1]
	switch first {
	case "-h", "-help", "help":
		runHelp(nil)
		return
	case "-v", "-version", "version":
		runVersion(nil)
		return
	}

	cmd, ok := cmds[first]
	if !ok {
		fmt.Printf("unknown command: %s\n", first)
		os.Exit(1)
	}
	if h, ok := handlers[first]; ok {
		h(cmd)
	}
}

/* boolFlag: read a bool-type flag; if no flags were explicitly set, fall back to the default item where name==def by:Leftyer dt:2026-09-21 */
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

/* stringFlag: read a string-type flag, return empty string if the flag does not exist by:Leftyer dt:2026-09-21 */
func stringFlag(fs *flag.FlagSet, name string) string {
	if f := fs.Lookup(name); f != nil {
		return f.Value.(flag.Getter).Get().(string)
	}
	return ""
}
