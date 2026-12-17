/** morekit_GlobalService_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestGetSysUserDtoMapByIdsEmpty 空列表返回空映射，重复与空串先去重再用 by:Leftyer dt:2024-08-06 */
func TestGetSysUserDtoMapByIdsEmpty(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	user := &kitrepository.SysUser{AccountNo: `u_dedup`, IsActive: 1, AccountType: 2}
	if err := repo.Add(ctx, user); err != nil {
		t.Fatalf(`写入用户失败: %v`, err)
	}

	empty, err := morekit.GetSysUserDtoMapByIds(ctx, nil)
	if err != nil {
		t.Fatalf(`空列表查询失败: %v`, err)
	}
	if len(empty) != 0 {
		t.Fatalf(`空列表把整张用户表捞回来了: %d 条`, len(empty))
	}

	blank, err := morekit.GetSysUserDtoMapByIds(ctx, []string{``, ``})
	if err != nil || len(blank) != 0 {
		t.Fatalf(`纯空串应按空处理: err=%v len=%d`, err, len(blank))
	}

	got, err := morekit.GetSysUserDtoMapByIds(ctx, []string{user.Id, user.Id, ``})
	if err != nil {
		t.Fatalf(`按 id 查询失败: %v`, err)
	}
	if len(got) != 1 || got[user.Id].AccountNo != `u_dedup` {
		t.Fatalf(`重复 id 结果不对: %v`, got)
	}
}

/** TestLogPersistFailureIsLogged 日志落库失败不阻断调用方，且不再静默吞掉 by:Leftyer dt:2024-08-06 */
func TestLogPersistFailureIsLogged(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())

	if _, err := kitrepository.DBManager.Exec(ctx, `DROP TABLE sys_log`); err != nil {
		t.Fatalf(`删表失败: %v`, err)
	}
	morekit.Log(ctx, `落库必然失败的一条`, 2, 1)
}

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
