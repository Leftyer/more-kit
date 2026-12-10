/** morekit_LogAction_test.go 审计标题截断与权限位上限：两条都把坏数据挡在写库之前 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestAddSysLogClipsTitle 直调 AddSysLog 传 50 字标题，落库必须只留 32 字 by:Leftyer dt:2024-08-06 */
func TestAddSysLogClipsTitle(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	long := strings.Repeat(`审计`, 25)
	if res := morekit.ManSysLogService().AddSysLog(ctx, kitrepository.SysLogDto{LogTitle: long, LogLevel: 2, LogType: 1, LogDescription: `正文`}); res.Code != 1 {
		t.Fatalf(`新增日志失败: %s`, res.Message)
	}
	var title string
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT logtitle FROM sys_log ORDER BY ctime DESC LIMIT 1`).Scan(&title); err != nil {
		t.Fatalf(`查 sys_log 失败: %v`, err)
	}
	if got := len([]rune(title)); got != 32 {
		t.Fatalf(`标题应截断到 32 字，实际 %d 字：%s`, got, title)
	}
}

/** TestEditSysLogClipsTitle 补录长标题同样截断，不能把整条编辑写失败 by:Leftyer dt:2024-08-06 */
func TestEditSysLogClipsTitle(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	svc := morekit.ManSysLogService()
	if res := svc.AddSysLog(ctx, kitrepository.SysLogDto{LogTitle: `原标题`, LogLevel: 1, LogType: 1}); res.Code != 1 {
		t.Fatalf(`新增日志失败: %s`, res.Message)
	}
	list, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysLogDto{LogTitle: `原标题`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`查日志失败: err=%v len=%d`, err, len(list))
	}
	if res := svc.EditSysLog(ctx, kitrepository.SysLogDto{Id: list[0].Id, LogTitle: strings.Repeat(`补录`, 20)}); res.Code != 1 {
		t.Fatalf(`编辑日志失败: %s`, res.Message)
	}
	got, err := kitrepository.SysLogRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysLogDto{Id: list[0].Id})
	if err != nil {
		t.Fatalf(`回查日志失败: %v`, err)
	}
	if n := len([]rune(got.LogTitle)); n != 32 {
		t.Fatalf(`补录标题应截断到 32 字，实际 %d 字`, n)
	}
}

/** TestAddSysActionRejectsBitOverflow 同组已有 1<<30 的位时，新操作不能再乘 2 递推 by:Leftyer dt:2024-08-06 */
func TestAddSysActionRejectsBitOverflow(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	if err := kitrepository.SysActionRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysAction{ActCode: `top`, ActName: `顶位`, ResourceType: 1, GroupType: 1, BitFlag: 1 << 30, SortOrder: 1}); err != nil {
		t.Fatalf(`造顶位操作失败: %v`, err)
	}
	res := morekit.ManSysActionService().AddSysAction(ctx, kitrepository.SysActionDto{ActCode: `next`, ActName: `越界`, ResourceType: 1, GroupType: 1})
	if res.Code == 1 {
		t.Fatal(`权限位已达上限时新增应被拒绝`)
	}
	if !strings.Contains(res.Message, `上限`) {
		t.Fatalf(`错误文案应点明上限，实际 %s`, res.Message)
	}
}

/** TestEditSysActionRejectsBadBit 宿主直传越界权限位必须被拒，不能让矩阵里出现负位 by:Leftyer dt:2024-08-06 */
func TestEditSysActionRejectsBadBit(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)
	act := &kitrepository.SysAction{ActCode: `view`, ActName: `查看`, ResourceType: 1, GroupType: 1, BitFlag: 1, SortOrder: 1}
	if err := repo.Add(ctx, act); err != nil {
		t.Fatalf(`造操作失败: %v`, err)
	}
	res := morekit.ManSysActionService().EditSysAction(ctx, kitrepository.SysActionDto{Id: act.Id, ActCode: `view`, ActName: `查看`, BitFlag: -4})
	if res.Code == 1 {
		t.Fatal(`负权限位应被拒绝`)
	}
}
