/*
 * morekit_Date_test.go Test-define
 * by:Leftyer
 * dt:2025-11-01
 */
package unitTest

import (
	"encoding/gob"
	"os"
	"path/filepath"
)

/* tmp 统一使用系统临时目录，避免硬编码盘符路径 by:Leftyer dt:2026-10-15 */
var tmp = func() string {
	dir, err := os.MkdirTemp("", "morekit-test-")
	if err != nil {
		panic(err)
	}
	return filepath.Clean(dir)
}()

/* initConfig by:Leftyer dt:2025-03-10 */
type CfgRe struct {
	Init float64 `json:"init"`
}

func init() {
	gob.Register(CfgRe{})
}
