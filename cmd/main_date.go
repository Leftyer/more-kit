/** main_date.go 日期子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** 日期 by:Leftyer dt:2024-08-06 */
func runDate(fs *flag.FlagSet) {
	var (
		cmd = fs.String(`c`, ``, `sub-command: format-day`)
		str = fs.String(`s`, ``, `input date string (format-day only)`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {
	case `format-day`:
		if *str == `` {
			fmt.Println(`date format-day: need -s string`)
			os.Exit(1)
		}
		out := morekit.DateFormatDay(*str)
		fmt.Println(`format-day →`, out)

	default:
		fmt.Println(`date: need -c format-day`)
		os.Exit(1)
	}
}
