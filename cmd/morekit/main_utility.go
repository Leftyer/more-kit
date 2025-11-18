/*
 * main_utility.go main-difine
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

/* Utility by:Leftyer dt:2025-11-01 */
func runUtility(fs *flag.FlagSet) {
	var (
		cmd     = fs.String("c", "", "sub-command: enc-md5 | appdata-path")
		str     = fs.String("s", "", "input string (enc-md5 only)")
		appName = fs.String("n", "", "app name (appdata-path only)")
	)
	fs.Parse(os.Args[3:])

	switch *cmd {
	case "enc-md5":
		if *str == "" {
			fmt.Println("utility enc-md5: need -s string")
			os.Exit(1)
		}
		out := morekit.EncMd5(*str)
		fmt.Println("md5 →", out)

	case "appdata-path":
		if *appName == "" {
			fmt.Println("utility appdata-path: need -n appName")
			os.Exit(1)
		}
		path, err := morekit.AppDataPath(*appName)
		if err != nil {
			fmt.Println("appdata-path err:", err)
			os.Exit(1)
		}
		fmt.Println("appdata-path →", path)

	default:
		fmt.Println("utility: need -c enc-md5 | appdata-path")
		os.Exit(1)
	}
}
