/** morekit_Service_Category_test.go 分类树成环防护、删节点清授权与登录快照容错的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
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
