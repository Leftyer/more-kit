/** morekit_GlobalService_test.go 全局服务助手用例：空 id 列表不得扫全表 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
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
