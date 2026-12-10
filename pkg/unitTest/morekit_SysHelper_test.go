/** morekit_SysHelper_test.go 启动期读取助手的空参数拦截用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestGetSysDictValueRejectsEmptyKey 空键会让 dickey 过滤被跳过，必须直接拒绝而不是返回任意字典行 by:Leftyer dt:2024-08-06 */
func TestGetSysDictValueRejectsEmptyKey(t *testing.T) {
	withServiceDB(t)
	_, err := morekit.GetSysDictValue(kitrepository.SystemContext(context.Background()), kitrepository.DBManager, ``)
	if err == nil || !strings.Contains(err.Error(), `字典键不能为空`) {
		t.Fatalf(`期望拒绝空键，实际 %v`, err)
	}
}

/** TestGetSysCategoryListByTypeRejectsZero categoryType 为零会把整棵分类树当成某类型返回 by:Leftyer dt:2024-08-06 */
func TestGetSysCategoryListByTypeRejectsZero(t *testing.T) {
	withServiceDB(t)
	list, err := morekit.GetSysCategoryListByType(kitrepository.SystemContext(context.Background()), 0)
	if err == nil || !strings.Contains(err.Error(), `分类类型必须为正整数`) {
		t.Fatalf(`期望拒绝零值类型，实际 err=%v list=%d`, err, len(list))
	}
}

/** TestErrDBUnavailableExported 宿主需要能拿到哨兵做 errors.Is 判定，门面必须转出该变量 by:Leftyer dt:2024-08-06 */
func TestErrDBUnavailableExported(t *testing.T) {
	_, err := kitrepository.SysUserRepo(nil).GetCount(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{})
	if !errors.Is(err, morekit.ErrDBUnavailable) {
		t.Fatalf(`门面 ErrDBUnavailable 应与仓储哨兵同一对象，实际 %v`, err)
	}
}
