/** morekit_test.go 测试公共初始化与 gob 注册类型 */

package unitTest

import (
	"context"
	"encoding/gob"
	"os"
	"path/filepath"
	"testing"

	"github.com/Leftyer/more-kit/internal/kitrepository"
)

/** 统一使用系统临时目录，避免硬编码盘符路径 */
var tmp = func() string {
	dir, err := os.MkdirTemp(``, `morekit-test-`)
	if err != nil {
		panic(err)
	}
	return filepath.Clean(dir)
}()

/** 用于 gob 注册的最小配置载体，Init 为初始化标记 */
type CfgRe struct {
	Init float64 `json:"init"`
}

/** 注册 gob 用例的最小配置载体 */
func init() {
	gob.Register(CfgRe{})
}

/** 造一条真实角色并返回 ID：角色权限服务会校验角色是否存在，用例不能再用假 ID */
func seedRole(t *testing.T, ctx context.Context, code, name string) string {
	t.Helper()
	role := &kitrepository.SysRole{RoleCode: code, RoleName: name}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, role); err != nil {
		t.Fatalf(`写入角色 %s 失败: %v`, code, err)
	}
	return role.Id
}
