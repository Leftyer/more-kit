/** morekit_DBGuard_test.go 库句柄缺失与审计标题截断的兜底校验 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestRepositoryRejectsNilDB 未注入库句柄时仓储方法必须返回 ErrDBUnavailable 而不是空接口 panic by:Leftyer dt:2024-08-06 */
func TestRepositoryRejectsNilDB(t *testing.T) {
	repo := kitrepository.SysUserRepo(nil)
	if _, err := repo.GetSingle(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`GetSingle 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if _, err := repo.GetPage(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`GetPage 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if err := repo.Add(kitrepository.SystemContext(context.Background()), &kitrepository.SysUser{AccountNo: `nil-db`}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`Add 应返回 ErrDBUnavailable，实际 %v`, err)
	}
	if err := repo.BatchRemove(kitrepository.SystemContext(context.Background()), []string{`11111111-1111-1111-1111-111111111111`}); !errors.Is(err, kitrepository.ErrDBUnavailable) {
		t.Fatalf(`BatchRemove 应返回 ErrDBUnavailable，实际 %v`, err)
	}
}

/** TestLogWithoutDBAndLogger 库未注入且日志函数被重置为 nil 时，Log 不能 panic by:Leftyer dt:2024-08-06 */
func TestLogWithoutDBAndLogger(t *testing.T) {
	oldLogger, oldDB := morekit.Logger, kitrepository.DBManager
	defer func() { morekit.SetManagerLogger(oldLogger); kitrepository.SetDBManager(oldDB) }()
	kitrepository.SetDBManager(nil)
	morekit.SetManagerLogger(nil)
	if morekit.Logger == nil {
		t.Fatal(`SetManagerLogger(nil) 应保留默认日志函数`)
	}
	morekit.Log(kitrepository.SystemContext(context.Background()), `库未初始化时的审计日志`, 2, 1)
}

/** TestLogTruncatesExplicitTitle 宿主自传标题超过 32 字时也要截断，避免 PG varchar(32) 写库失败 by:Leftyer dt:2024-08-06 */
func TestLogTruncatesExplicitTitle(t *testing.T) {
	withServiceDB(t)
	long := strings.Repeat(`长`, 50)
	morekit.Log(kitrepository.SystemContext(context.Background()), `正文`, 2, 1, long)
	var title string
	if err := kitrepository.DBManager.QueryRow(kitrepository.SystemContext(context.Background()), `SELECT logtitle FROM sys_log ORDER BY ctime DESC LIMIT 1`).Scan(&title); err != nil {
		t.Fatalf(`查 sys_log 失败: %v`, err)
	}
	if got := len([]rune(title)); got != 32 {
		t.Fatalf(`标题应截断到 32 字，实际 %d 字：%s`, got, title)
	}
}
