/* morekit_Service_DictReserve_test.go 字典键去空白与启动期保留键保护的用例 by:Leftyer dt:2026-12-04 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* kitSeedDict 直接写一条字典项，绕过门面的排序与查重 */
func kitSeedDict(t *testing.T, dickey, dicVal string, dicType int) *kitrepository.SysDict {
	t.Helper()
	dict := &kitrepository.SysDict{Dickey: dickey, DicVal: dicVal, DicType: dicType, SortOrder: 1}
	if err := kitrepository.SysDictRepo(kitrepository.DBManager).Add(context.Background(), dict); err != nil {
		t.Fatalf("造字典失败: %v", err)
	}
	return dict
}

/* TestAddSysDictTrimsKey 键带首尾空格落库去空白，纯空格键与纯空格值都拒绝 */
func TestAddSysDictTrimsKey(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	res := svc.AddSysDict(ctx, kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "  PRODUCTNAME  ", DicVal: "豆包办公", DicType: 1,
	}})
	if res.Code != 1 {
		t.Fatalf("去空白新增应成功, got %v %s", res.Code, res.Message)
	}
	list, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetList(
		ctx, kitrepository.SysDictDto{SysDict: kitrepository.SysDict{Dickey: "PRODUCTNAME"}},
	)
	if err != nil || len(list) != 1 {
		t.Fatalf("应能按无空格键查到, got %d %v", len(list), err)
	}

	if res := svc.AddSysDict(ctx, kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "   ", DicVal: "x", DicType: 1,
	}}); res.Code != 0 {
		t.Fatalf("纯空格键应拒绝, got %v", res.Code)
	}
	if res := svc.AddSysDict(ctx, kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "BLANKVAL", DicVal: "   ", DicType: 1,
	}}); res.Code != 0 {
		t.Fatalf("纯空格值应拒绝, got %v", res.Code)
	}
}

/* TestRemoveSysDictReserve 保留键单删被拒、批删自动跳过，普通键照常删 */
func TestRemoveSysDictReserve(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	version := kitSeedDict(t, "LASTESTVERSION", "0.4.61", 1)
	product := kitSeedDict(t, "PRODUCTNAME", "豆包办公", 1)
	normal := kitSeedDict(t, "THEME", "dark", 1)

	res := svc.RemoveSysDict(ctx, version.Id)
	if res.Code != 0 {
		t.Fatalf("保留键单删应拒绝, got %v %s", res.Code, res.Message)
	}

	res = svc.BatchRemoveSysDict(ctx, []string{version.Id, product.Id, normal.Id})
	if res.Code != 1 {
		t.Fatalf("批删应成功, got %v %s", res.Code, res.Message)
	}
	left, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysDictDto{})
	if err != nil {
		t.Fatalf("查剩余字典失败: %v", err)
	}
	if len(left) != 2 {
		t.Fatalf("应只剩两个保留键, got %d", len(left))
	}

	res = svc.BatchRemoveSysDict(ctx, []string{version.Id, product.Id})
	if res.Code != 0 {
		t.Fatalf("全为保留键应拒绝, got %v", res.Code)
	}
}

/* TestEditSysDictReserveKey 保留键禁止改名但允许改值，普通键改名照常 */
func TestEditSysDictReserveKey(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	version := kitSeedDict(t, "LASTESTVERSION", "0.4.60", 1)
	normal := kitSeedDict(t, "THEME", "dark", 2)

	res := svc.EditSysDict(ctx, kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "LATESTVERSION", DicVal: "0.4.61", DicType: 1,
	}})
	if res.Code != 0 {
		t.Fatalf("缺 ID 应拒绝, got %v", res.Code)
	}

	rename := kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "LATESTVERSION", DicVal: "0.4.61", DicType: 1,
	}}
	rename.Id = version.Id
	if res := svc.EditSysDict(ctx, rename); res.Code != 0 {
		t.Fatalf("保留键改名应拒绝, got %v %s", res.Code, res.Message)
	}

	revalue := kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "LASTESTVERSION", DicVal: "0.4.61", DicType: 1,
	}}
	revalue.Id = version.Id
	if res := svc.EditSysDict(ctx, revalue); res.Code != 1 {
		t.Fatalf("保留键改值应成功, got %v %s", res.Code, res.Message)
	}

	normalEdit := kitrepository.SysDictDto{SysDict: kitrepository.SysDict{
		Dickey: "THEME_MODE", DicVal: "light", DicType: 2,
	}}
	normalEdit.Id = normal.Id
	if res := svc.EditSysDict(ctx, normalEdit); res.Code != 1 {
		t.Fatalf("普通键改名应成功, got %v %s", res.Code, res.Message)
	}
}
