/** main_utility.go 工具子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** Utility by:Leftyer dt:2024-08-06 */
func runUtility(fs *flag.FlagSet) {
	var (
		cmd     = fs.String(`c`, ``, `sub-command: appdata-path`)
		appName = fs.String(`n`, ``, `app name (appdata-path)`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {

	/**-------------------- Tool Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `appdata-path`:
		if *appName == `` {
			fmt.Println(`utility appdata-path: need -n appName`)
			os.Exit(1)
		}
		path, err := morekit.AppDataPath(*appName)
		if err != nil {
			fmt.Println(`appdata-path err:`, err)
			os.Exit(1)
		}
		fmt.Println(`appdata-path →`, path)
	/**-------------------- Tool End -------------------- by:Leftyer dt:2024-08-06 */

	default:
		fmt.Println(`utility: need -c <cmd>
		Tool:              appdata-path`)
		os.Exit(1)
	}
}
