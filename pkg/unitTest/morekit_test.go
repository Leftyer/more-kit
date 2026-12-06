/** morekit_test.go 测试公共初始化与 gob 注册类型 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"encoding/gob"
	"os"
	"path/filepath"
)

/** tmp 统一使用系统临时目录，避免硬编码盘符路径 by:Leftyer dt:2024-08-06 */
var tmp = func() string {
	dir, err := os.MkdirTemp(``, `morekit-test-`)
	if err != nil {
		panic(err)
	}
	return filepath.Clean(dir)
}()

/** CfgRe 用于 gob 注册的最小配置载体，Init 为初始化标记 by:Leftyer dt:2024-08-06 */
type CfgRe struct {
	Init float64 `json:"init"`
}

/** init 注册 gob 用例的最小配置载体 by:Leftyer dt:2024-08-06 */
func init() {
	gob.Register(CfgRe{})
}
