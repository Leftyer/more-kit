/*
 * main_date.go main-difine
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

/* Date by:Leftyer dt:2025-11-01 */
func runDate(fs *flag.FlagSet) {
	var (
		cmd = fs.String("c", "", "sub-command: format-day")
		str = fs.String("s", "", "input date string (format-day only)")
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {
	case "format-day":
		if *str == "" {
			fmt.Println("date format-day: need -s string")
			os.Exit(1)
		}
		out := morekit.DateFormatDay(*str)
		fmt.Println("format-day →", out)

	default:
		fmt.Println("date: need -c format-day")
		os.Exit(1)
	}
}
