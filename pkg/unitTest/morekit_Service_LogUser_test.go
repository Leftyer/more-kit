/** morekit_Service_LogUser_test.go 日志补录与保留账号删除保护的服务层用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** withServiceDB 把服务层全局 DBManager 与登录快照一并对齐临时库，用例结束恢复原值 by:Leftyer dt:2024-08-06 */
func withServiceDB(t *testing.T) {
	t.Helper()
	prevDB, prevUser := kitrepository.DBManager, kitrepository.GetCurrentUserInfo()
	morekit.SetDBManager(newKitRepoSysDB(t))
	kitrepository.SetCurrentUserInfo(nil)
	t.Cleanup(func() {
		morekit.SetDBManager(prevDB)
		kitrepository.SetCurrentUserInfo(prevUser)
	})
}

/** TestEditSysLogKeepsUnsetFields 补录只带标题时，原描述/操作人/级别/分类必须原样保留 by:Leftyer dt:2024-08-06 */
func TestEditSysLogKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysLogRepo(kitrepository.DBManager)
	log := &kitrepository.SysLog{LogTitle: `原始标题`, LogDescription: `原始描述`, Operator: `u001`, LogLevel: 2, LogType: 3}
	if err := repo.Add(ctx, log); err != nil {
		t.Fatalf(`写入日志失败: %v`, err)
	}
	if res := morekit.ManSysLogService().EditSysLog(ctx, kitrepository.SysLogDto{Id: log.Id, LogTitle: `补录标题`}); res.Code != 1 {
		t.Fatalf(`补录应成功，实际: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysLogDto{Id: log.Id})
	if err != nil {
		t.Fatalf(`回读日志失败: %v`, err)
	}
	if got.LogTitle != `补录标题` {
		t.Fatalf(`标题应被覆盖，实际 %q`, got.LogTitle)
	}
	if got.LogDescription != `原始描述` || got.Operator != `u001` || got.LogLevel != 2 || got.LogType != 3 {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestRemoveSysUserProtectsRootByAccountType 根账号保护按表内 accounttype 判定 数据库重建后 UUID 变化，白名单不再命中，删除必须仍被拒绝 by:Leftyer dt:2024-08-06 */
func TestRemoveSysUserProtectsRootByAccountType(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysUserRepo(kitrepository.DBManager)
	root := &kitrepository.SysUser{AccountNo: `root_dynamic`, IsActive: 1, AccountType: 1}
	normal := &kitrepository.SysUser{AccountNo: `normal_user`, IsActive: 1, AccountType: 2}
	for _, u := range []*kitrepository.SysUser{root, normal} {
		if err := repo.Add(ctx, u); err != nil {
			t.Fatalf(`写入用户失败: %v`, err)
		}
	}
	if kitrepository.IgnoreRootsUser(root.Id) {
		t.Fatalf(`用例前提失效：动态生成的根账号不应命中 UUID 白名单`)
	}
	if res := morekit.ManSysUserService().RemoveSysUser(ctx, root.Id); res.Code == 1 {
		t.Fatalf(`根账号必须拒绝删除`)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id}); err != nil {
		t.Fatalf(`根账号被误删: %v`, err)
	}
	if res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{root.Id}); res.Code == 1 {
		t.Fatalf(`只含根账号的批量删除必须拒绝`)
	}
	if res := morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{root.Id, normal.Id}); res.Code != 1 {
		t.Fatalf(`混入普通账号的批量删除应成功，实际: %s`, res.Message)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: normal.Id}); !errors.Is(err, kitrepository.ErrRecordNotFound) {
		t.Fatalf(`普通账号应已软删除，实际: %v`, err)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysUserDto{Id: root.Id}); err != nil {
		t.Fatalf(`批量删除不得波及根账号: %v`, err)
	}
}
