/** morekit_Service_ActionBit_test.go 操作权限位唯一、空白入参与空分组返回形态的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"reflect"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitSeedAction 直接写入一条操作，绕过服务层以便造重复位 by:Leftyer dt:2024-08-06 */
func kitSeedAction(t *testing.T, code string, resourceType, groupType int, bit int64) *kitrepository.SysAction {
	t.Helper()
	act := &kitrepository.SysAction{ActCode: code, ActName: code + `名`, ResourceType: resourceType, GroupType: groupType, BitFlag: bit, SortOrder: 1}
	if err := kitrepository.SysActionRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), act); err != nil {
		t.Fatalf(`写入操作失败: %v`, err)
	}
	return act
}

/** TestAddSysActionRejectsBlank 空白编码/名称要被拒，带首尾空格的编码去空白后查重 by:Leftyer dt:2024-08-06 */
func TestAddSysActionRejectsBlank(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysActionService()
	if res := svc.AddSysAction(ctx, kitrepository.SysActionDto{ActCode: `  `, ActName: `新增`, ResourceType: 1, GroupType: 1}); res.Code != 0 || res.Message != `操作编码不能为空` {
		t.Fatalf(`空白编码应被拒，实际 code=%v msg=%s`, res.Code, res.Message)
	}
	kitSeedAction(t, `add`, 1, 1, 1)
	if res := svc.AddSysAction(ctx, kitrepository.SysActionDto{ActCode: ` add `, ActName: `重复`, ResourceType: 1, GroupType: 1}); res.Code != 0 {
		t.Fatalf(`去空白后同编码应被拒，实际 code=%v`, res.Code)
	}
}

/** TestEditSysActionRejectsBitConflict 同资源同分组内权限位撞车必须拒绝，否则勾一个等于勾两个 by:Leftyer dt:2024-08-06 */
func TestEditSysActionRejectsBitConflict(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	first := kitSeedAction(t, `view`, 1, 1, 1)
	second := kitSeedAction(t, `edit`, 1, 1, 2)
	dto := kitrepository.SysActionDto{ActCode: `edit`, ActName: `编辑`, ResourceType: 1, GroupType: 1, BitFlag: 1, SortOrder: 1, Id: second.Id}
	res := morekit.ManSysActionService().EditSysAction(ctx, dto)
	if res.Code != 0 {
		t.Fatalf(`权限位与同组操作冲突应被拒，实际 code=%v`, res.Code)
	}
	dto.BitFlag = 4
	if res := morekit.ManSysActionService().EditSysAction(ctx, dto); res.Code != 1 {
		t.Fatalf(`空闲权限位应可保存，实际 %s`, res.Message)
	}
	saved, err := kitrepository.SysActionRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysActionDto{Id: second.Id})
	if err != nil || saved.BitFlag != 4 {
		t.Fatalf(`权限位未更新: %+v %v`, saved, err)
	}
	_ = first
}

/** TestGetSysActionGroupedEmptyIsArray 无数据时返回空数组而不是 null，宿主直接 map 不会抛错 by:Leftyer dt:2024-08-06 */
func TestGetSysActionGroupedEmptyIsArray(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	res := morekit.ManSysActionService().GetSysActionGrouped(ctx, kitrepository.SysActionQuery{})
	if res.Code != 1 {
		t.Fatalf(`查询失败: %s`, res.Message)
	}
	value := reflect.ValueOf(res.Data)
	if !value.IsValid() || value.Kind() != reflect.Slice {
		t.Fatalf(`应返回切片，实际 %T`, res.Data)
	}
	if value.IsNil() {
		t.Fatalf(`空库返回了 nil 切片，JSON 序列化后是 null`)
	}
	if value.Len() != 0 {
		t.Fatalf(`空库应返回 0 组，实际 %d`, value.Len())
	}
}
