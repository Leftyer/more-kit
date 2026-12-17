/** service_sys_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"reflect"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** kitSeedCategory 写入一个分类节点并返回实体 by:Leftyer dt:2024-08-06 */
func kitSeedCategory(t *testing.T, title, parentId string, cateType int) *kitrepository.SysCategory {
	t.Helper()
	cate := &kitrepository.SysCategory{Title: title, Icon: `icon`, Tag: title, CategoryType: cateType, CategoryStatus: 1, ParentId: parentId}
	if err := kitrepository.SysCategoryRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), cate); err != nil {
		t.Fatalf(`写入分类失败: %v`, err)
	}
	return cate
}

/** TestEditSysCategoryRejectsDanglingParent 父级不存在时必须报错；旧实现吞掉 NotFound 静默放行 by:Leftyer dt:2024-08-06 */
func TestEditSysCategoryRejectsDanglingParent(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cate := kitSeedCategory(t, `菜单A`, ``, 3)
	dto := kitrepository.SysCategoryDto{Title: `菜单A`, Icon: `icon`, Tag: `菜单A`, CategoryType: 3}
	dto.Id, dto.ParentId = cate.Id, `no-such-parent`
	res := morekit.ManSysCategoryService().EditSysCategory(ctx, dto)
	if res.Code != 0 || res.Message != `父级分类不存在` {
		t.Fatalf(`应拦下不存在的父级，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysCategoryBreaksOnDirtyRing 表里已有环时上溯必须按步数上限退出，不能挂住请求 by:Leftyer dt:2024-08-06 */
func TestEditSysCategoryBreaksOnDirtyRing(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	a := &kitrepository.SysCategory{Title: `环A`, Icon: `icon`, Tag: `环A`, CategoryType: 3, CategoryStatus: 1}
	b := &kitrepository.SysCategory{Title: `环B`, Icon: `icon`, Tag: `环B`, CategoryType: 3, CategoryStatus: 1}
	repo := kitrepository.SysCategoryRepo(kitrepository.DBManager)
	if err := repo.Add(ctx, a); err != nil {
		t.Fatalf(`写入 A 失败: %v`, err)
	}
	if err := repo.Add(ctx, b); err != nil {
		t.Fatalf(`写入 B 失败: %v`, err)
	}
	a.ParentId, b.ParentId = b.Id, a.Id
	if err := repo.Edit(ctx, a); err != nil {
		t.Fatalf(`造环 A 失败: %v`, err)
	}
	if err := repo.Edit(ctx, b); err != nil {
		t.Fatalf(`造环 B 失败: %v`, err)
	}
	leaf := kitSeedCategory(t, `叶子`, ``, 3)
	dto := kitrepository.SysCategoryDto{Title: `叶子`, Icon: `icon`, Tag: `叶子`, CategoryType: 3}
	dto.Id, dto.ParentId = leaf.Id, a.Id
	res := morekit.ManSysCategoryService().EditSysCategory(ctx, dto)
	if res.Code != 0 || res.Message != `父级分类层级异常，可能存在循环引用，请先修正数据` {
		t.Fatalf(`脏环应被识别，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestRemoveSysCategoryClearsRolePermis 删除菜单节点后不能留孤儿授权 by:Leftyer dt:2024-08-06 */
func TestRemoveSysCategoryClearsRolePermis(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	cate := kitSeedCategory(t, `待删菜单`, ``, 3)
	other := kitSeedCategory(t, `保留菜单`, ``, 3)
	permis := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, menuId := range []string{cate.Id, other.Id} {
		if err := permis.Add(ctx, &kitrepository.SysRolePermis{RoleId: `role1`, MenuId: menuId, ResourceType: 1}); err != nil {
			t.Fatalf(`写入授权失败: %v`, err)
		}
	}
	if res := morekit.ManSysCategoryService().RemoveSysCategory(ctx, cate.Id); res.Code != 1 {
		t.Fatalf(`删除分类失败: %s`, res.Message)
	}
	left, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{MenuId: cate.Id})
	if err != nil {
		t.Fatalf(`查询授权失败: %v`, err)
	}
	if len(left) != 0 {
		t.Fatalf(`被删菜单的授权应清空，剩余 %d 条`, len(left))
	}
	keep, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{MenuId: other.Id})
	if err != nil || len(keep) != 1 {
		t.Fatalf(`其他菜单授权不得受影响: len=%d err=%v`, len(keep), err)
	}
}

/** TestSyncCurrentUserInfoRejectsMissingUser 用户不存在时不得伪造空快照返回成功 by:Leftyer dt:2024-08-06 */
func TestSyncCurrentUserInfoRejectsMissingUser(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	res := morekit.ManGlobalService().SyncCurrentUserInfo(ctx, kitrepository.SysUserQuery{Id: `ghost`})
	if res.Code != 0 {
		t.Fatalf(`不存在的用户应同步失败，实际 code=%v`, res.Code)
	}
	user := &kitrepository.SysUser{AccountNo: `leftyer`, AccountType: 1, IsActive: 1}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(ctx, user); err != nil {
		t.Fatalf(`写入用户失败: %v`, err)
	}
	ok := morekit.ManGlobalService().SyncCurrentUserInfo(ctx, kitrepository.SysUserQuery{Id: user.Id})
	if ok.Code != 1 {
		t.Fatalf(`存在用户应同步成功: %s`, ok.Message)
	}
	if cur := kitrepository.GetCurrentUserInfo(); cur == nil || cur.Id != user.Id {
		t.Fatalf(`登录快照未写入: %+v`, cur)
	}
}

/** kitSeedDict 直接写一条字典项，绕过门面的排序与查重 by:Leftyer dt:2024-08-06 */
func kitSeedDict(t *testing.T, dickey, dicVal string, dicType int) *kitrepository.SysDict {
	t.Helper()
	dict := &kitrepository.SysDict{Dickey: dickey, DicVal: dicVal, DicType: dicType, SortOrder: 1}
	if err := kitrepository.SysDictRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), dict); err != nil {
		t.Fatalf(`造字典失败: %v`, err)
	}
	return dict
}

/** TestAddSysDictTrimsKey 键带首尾空格落库去空白，纯空格键与纯空格值都拒绝 by:Leftyer dt:2024-08-06 */
func TestAddSysDictTrimsKey(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	res := svc.AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `  PRODUCTNAME  `, DicVal: `豆包办公`, DicType: 1})
	if res.Code != 1 {
		t.Fatalf(`去空白新增应成功, got %v %s`, res.Code, res.Message)
	}
	list, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysDictDto{Dickey: `PRODUCTNAME`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`应能按无空格键查到, got %d %v`, len(list), err)
	}

	if res := svc.AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `   `, DicVal: `x`, DicType: 1}); res.Code != 0 {
		t.Fatalf(`纯空格键应拒绝, got %v`, res.Code)
	}
	if res := svc.AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `BLANKVAL`, DicVal: `   `, DicType: 1}); res.Code != 0 {
		t.Fatalf(`纯空格值应拒绝, got %v`, res.Code)
	}
}

/** TestRemoveSysDictReserve 保留键单删被拒、批删自动跳过，普通键照常删 by:Leftyer dt:2024-08-06 */
func TestRemoveSysDictReserve(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	version := kitSeedDict(t, `LASTESTVERSION`, `0.4.61`, 1)
	product := kitSeedDict(t, `PRODUCTNAME`, `豆包办公`, 1)
	normal := kitSeedDict(t, `THEME`, `dark`, 1)

	res := svc.RemoveSysDict(ctx, version.Id)
	if res.Code != 0 {
		t.Fatalf(`保留键单删应拒绝, got %v %s`, res.Code, res.Message)
	}

	res = svc.BatchRemoveSysDict(ctx, []string{version.Id, product.Id, normal.Id})
	if res.Code != 1 {
		t.Fatalf(`批删应成功, got %v %s`, res.Code, res.Message)
	}
	left, err := kitrepository.SysDictRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysDictDto{})
	if err != nil {
		t.Fatalf(`查剩余字典失败: %v`, err)
	}
	if len(left) != 2 {
		t.Fatalf(`应只剩两个保留键, got %d`, len(left))
	}

	res = svc.BatchRemoveSysDict(ctx, []string{version.Id, product.Id})
	if res.Code != 0 {
		t.Fatalf(`全为保留键应拒绝, got %v`, res.Code)
	}
}

/** TestEditSysDictReserveKey 保留键禁止改名但允许改值，普通键改名照常 by:Leftyer dt:2024-08-06 */
func TestEditSysDictReserveKey(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	svc := morekit.ManSysDictService()

	version := kitSeedDict(t, `LASTESTVERSION`, `0.4.60`, 1)
	normal := kitSeedDict(t, `THEME`, `dark`, 2)

	res := svc.EditSysDict(ctx, kitrepository.SysDictDto{Dickey: `LATESTVERSION`, DicVal: `0.4.61`, DicType: 1})
	if res.Code != 0 {
		t.Fatalf(`缺 ID 应拒绝, got %v`, res.Code)
	}

	rename := kitrepository.SysDictDto{Dickey: `LATESTVERSION`, DicVal: `0.4.61`, DicType: 1, Id: version.Id}
	if res := svc.EditSysDict(ctx, rename); res.Code != 0 {
		t.Fatalf(`保留键改名应拒绝, got %v %s`, res.Code, res.Message)
	}

	revalue := kitrepository.SysDictDto{Dickey: `LASTESTVERSION`, DicVal: `0.4.61`, DicType: 1, Id: version.Id}
	if res := svc.EditSysDict(ctx, revalue); res.Code != 1 {
		t.Fatalf(`保留键改值应成功, got %v %s`, res.Code, res.Message)
	}

	normalEdit := kitrepository.SysDictDto{Dickey: `THEME_MODE`, DicVal: `light`, DicType: 2, Id: normal.Id}
	if res := svc.EditSysDict(ctx, normalEdit); res.Code != 1 {
		t.Fatalf(`普通键改名应成功, got %v %s`, res.Code, res.Message)
	}
}

/** kitSeedOrg 写入一个组织节点并返回实体 by:Leftyer dt:2024-08-06 */
func kitSeedOrg(t *testing.T, code, parentId string) *kitrepository.SysOrg {
	t.Helper()
	org := &kitrepository.SysOrg{OrgCode: code, OrgName: code + `名`, ParentId: parentId, SortOrder: 1}
	if err := kitrepository.SysOrgRepo(kitrepository.DBManager).Add(kitrepository.SystemContext(context.Background()), org); err != nil {
		t.Fatalf(`写入组织失败: %v`, err)
	}
	return org
}

/** TestEditSysOrgRejectsDanglingParent 父级不存在时必须报错 by:Leftyer dt:2024-08-06 */
func TestEditSysOrgRejectsDanglingParent(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	org := kitSeedOrg(t, `ORG-A`, ``)
	dto := kitrepository.SysOrgDto{OrgCode: `ORG-A`, OrgName: `ORG-A名`, SortOrder: 1}
	dto.Id, dto.ParentId = org.Id, `missing-parent`
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 0 || res.Message != `父级组织不存在` {
		t.Fatalf(`应拦下不存在的父级，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysOrgRejectsCycle 父级选到自己的子孙必须拒绝 by:Leftyer dt:2024-08-06 */
func TestEditSysOrgRejectsCycle(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := kitSeedOrg(t, `ROOT`, ``)
	child := kitSeedOrg(t, `CHILD`, root.Id)
	dto := kitrepository.SysOrgDto{OrgCode: `ROOT`, OrgName: `ROOT名`, SortOrder: 1}
	dto.Id, dto.ParentId = root.Id, child.Id
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 0 || res.Message != `不能将父级设置为自己的子组织，避免循环引用` {
		t.Fatalf(`成环应被拒绝，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestRemoveSysOrgClearsUserBinds 删组织后用户绑定必须一起清掉，不能留着指向已删组织 by:Leftyer dt:2024-08-06 */
func TestRemoveSysOrgClearsUserBinds(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	org := kitSeedOrg(t, `ORG-X`, ``)
	keep := kitSeedOrg(t, `ORG-Y`, ``)
	binds := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	for _, orgId := range []string{org.Id, keep.Id} {
		if err := binds.Add(ctx, &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: orgId, RoleId: `r1`}); err != nil {
			t.Fatalf(`写入绑定失败: %v`, err)
		}
	}
	if res := morekit.ManSysOrgService().RemoveSysOrg(ctx, org.Id); res.Code != 1 {
		t.Fatalf(`删除组织失败: %s`, res.Message)
	}
	left, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgId: org.Id})
	if err != nil {
		t.Fatalf(`查询绑定失败: %v`, err)
	}
	if len(left) != 0 {
		t.Fatalf(`已删组织的绑定应清空，剩余 %d`, len(left))
	}
	if rest, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{OrgId: keep.Id}); err != nil || len(rest) != 1 {
		t.Fatalf(`其他组织绑定不得受影响: len=%d err=%v`, len(rest), err)
	}
}

/** TestBatchRemoveSysOrgChecksChildrenOnce 批量删除一次查子节点，命中任一子节点整批拒绝 by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysOrgChecksChildrenOnce(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	root := kitSeedOrg(t, `B-ROOT`, ``)
	kitSeedOrg(t, `B-CHILD`, root.Id)
	lonely := kitSeedOrg(t, `B-LONELY`, ``)
	res := morekit.ManSysOrgService().BatchRemoveSysOrg(ctx, []string{lonely.Id, root.Id})
	if res.Code != 0 {
		t.Fatalf(`有子组织时整批应拒绝，实际 code=%v`, res.Code)
	}
	if again, _ := kitrepository.SysOrgRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysOrgDto{Id: lonely.Id}); again == nil {
		t.Fatal(`整批拒绝时不得删除任何一行`)
	}
	if res := morekit.ManSysOrgService().BatchRemoveSysOrg(ctx, []string{lonely.Id}); res.Code != 1 {
		t.Fatalf(`无子节点应删成功: %s`, res.Message)
	}
}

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
