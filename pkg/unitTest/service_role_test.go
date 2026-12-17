/** service_role_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitencryption"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestRemoveSysRoleProtectsByRoleCode 保留角色按 rolecode 判定，换机器后 UUID 变了也要拦住 by:Leftyer dt:2024-08-06 */
func TestRemoveSysRoleProtectsByRoleCode(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	admin := &kitrepository.SysRole{RoleCode: `admin`, RoleName: `管理员`, SortOrder: 1}
	normal := &kitrepository.SysRole{RoleCode: `viewer`, RoleName: `只读`, SortOrder: 2}
	for _, r := range []*kitrepository.SysRole{admin, normal} {
		if err := repo.Add(ctx, r); err != nil {
			t.Fatalf(`写入角色失败: %v`, err)
		}
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, admin.Id); res.Code != 0 {
		t.Fatalf(`admin 角色应禁止删除，实际 code=%v`, res.Code)
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, normal.Id); res.Code != 1 {
		t.Fatalf(`普通角色应可删除: %s`, res.Message)
	}
}

/** TestBatchRemoveSysRoleKeepsArgIntact 批量删除剔除保留角色时不改写入参 by:Leftyer dt:2024-08-06 */
func TestBatchRemoveSysRoleKeepsArgIntact(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	root := &kitrepository.SysRole{RoleCode: `root`, RoleName: `超管`, SortOrder: 1}
	normal := &kitrepository.SysRole{RoleCode: `editor`, RoleName: `编辑`, SortOrder: 2}
	for _, r := range []*kitrepository.SysRole{root, normal} {
		if err := repo.Add(ctx, r); err != nil {
			t.Fatalf(`写入角色失败: %v`, err)
		}
	}
	ids := []string{root.Id, normal.Id}
	if res := morekit.ManSysRoleService().BatchRemoveSysRole(ctx, ids); res.Code != 1 {
		t.Fatalf(`批量删除失败: %s`, res.Message)
	}
	if ids[0] != root.Id || ids[1] != normal.Id {
		t.Fatalf(`入参切片被就地改写: %v`, ids)
	}
	if _, err := repo.GetSingle(ctx, kitrepository.SysRoleDto{Id: root.Id}); err != nil {
		t.Fatalf(`保留角色不得被删: %v`, err)
	}
}

/** TestRemoveSysRoleClearsAssets 删角色要一并清掉它的授权行与用户绑定 by:Leftyer dt:2024-08-06 */
func TestRemoveSysRoleClearsAssets(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	role := &kitrepository.SysRole{RoleCode: `temp`, RoleName: `临时`, SortOrder: 1}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, role); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	permis := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	if err := permis.Add(ctx, &kitrepository.SysRolePermis{RoleId: role.Id, MenuId: `m1`, ResourceType: 1}); err != nil {
		t.Fatalf(`写入授权失败: %v`, err)
	}
	binds := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager)
	if err := binds.Add(ctx, &kitrepository.SysUserOrgRole{UserId: `u1`, OrgId: `o1`, RoleId: role.Id}); err != nil {
		t.Fatalf(`写入绑定失败: %v`, err)
	}
	if res := morekit.ManSysRoleService().RemoveSysRole(ctx, role.Id); res.Code != 1 {
		t.Fatalf(`删除角色失败: %s`, res.Message)
	}
	if left, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: role.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`角色授权应清空: len=%d err=%v`, len(left), err)
	}
	if left, err := binds.GetList(ctx, kitrepository.SysUserOrgRoleDto{RoleId: role.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`角色绑定应清空: len=%d err=%v`, len(left), err)
	}
}

/** TestRemoveSysActionClearsPermis 删操作后授权位不能留着悬空 actionid by:Leftyer dt:2024-08-06 */
func TestRemoveSysActionClearsPermis(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	act := &kitrepository.SysAction{ActCode: `EDIT`, ActName: `编辑`, ResourceType: 1, BitFlag: 2}
	keep := &kitrepository.SysAction{ActCode: `VIEW`, ActName: `查看`, ResourceType: 1, BitFlag: 1}
	repo := kitrepository.SysActionRepo(kitrepository.DBManager)
	for _, a := range []*kitrepository.SysAction{act, keep} {
		if err := repo.Add(ctx, a); err != nil {
			t.Fatalf(`写入操作失败: %v`, err)
		}
	}
	permis := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	for _, actionId := range []string{act.Id, keep.Id} {
		if err := permis.Add(ctx, &kitrepository.SysRolePermis{RoleId: `r1`, MenuId: `m1`, ActionId: actionId, ResourceType: 1}); err != nil {
			t.Fatalf(`写入授权失败: %v`, err)
		}
	}
	if res := morekit.ManSysActionService().RemoveSysAction(ctx, act.Id); res.Code != 1 {
		t.Fatalf(`删除操作失败: %s`, res.Message)
	}
	if left, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{ActionId: act.Id}); err != nil || len(left) != 0 {
		t.Fatalf(`被删操作的授权应清空: len=%d err=%v`, len(left), err)
	}
	if rest, err := permis.GetList(ctx, kitrepository.SysRolePermisDto{ActionId: keep.Id}); err != nil || len(rest) != 1 {
		t.Fatalf(`其他操作的授权不得受影响: len=%d err=%v`, len(rest), err)
	}
}

/** TestAddSysRoleSortOrderAppends 新角色排序号顺延到末尾 by:Leftyer dt:2024-08-06 */
func TestAddSysRoleSortOrderAppends(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	seeded := &kitrepository.SysRole{RoleCode: `first`, RoleName: `第一`, SortOrder: 7}
	if err := repo.Add(ctx, seeded); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	res := morekit.ManSysRoleService().AddSysRole(ctx, kitrepository.SysRoleDto{RoleCode: `second`, RoleName: `第二`})
	if res.Code != 1 {
		t.Fatalf(`新增角色失败: %s`, res.Message)
	}
	list, err := repo.GetList(ctx, kitrepository.SysRoleDto{RoleCode: `second`})
	if err != nil || len(list) != 1 {
		t.Fatalf(`回读失败: len=%d err=%v`, len(list), err)
	}
	if list[0].SortOrder != 8 {
		t.Fatalf(`排序号应顺延为 8，实际 %d`, list[0].SortOrder)
	}
}

/** TestEditSysRolePermisKeepsUnsetFields 权限矩阵只回传一格时，roleid/menuid 必须保留 by:Leftyer dt:2024-08-06 */
func TestEditSysRolePermisKeepsUnsetFields(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	rp := &kitrepository.SysRolePermis{RoleId: `role1`, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1, DataScope: 2, Extensions: `{"a":1}`}
	if err := repo.Add(ctx, rp); err != nil {
		t.Fatalf(`写入授权失败: %v`, err)
	}
	if res := morekit.ManSysRolePermisService().EditSysRolePermis(ctx, kitrepository.SysRolePermisDto{Id: rp.Id, DataScope: 3}); res.Code != 1 {
		t.Fatalf(`编辑授权失败: %s`, res.Message)
	}
	got, err := repo.GetSingle(ctx, kitrepository.SysRolePermisDto{Id: rp.Id})
	if err != nil {
		t.Fatalf(`回读授权失败: %v`, err)
	}
	if got.DataScope != 3 {
		t.Fatalf(`datascope 应被覆盖，实际 %d`, got.DataScope)
	}
	if got.RoleId != `role1` || got.MenuId != `menu1` || got.ActionId != `act1` || got.Extensions != `{"a":1}` {
		t.Fatalf(`未提交字段被清空: %+v`, got)
	}
}

/** TestClearByRoleRemovesAll 按角色清空必须一次清干净，且不碰其他角色 by:Leftyer dt:2024-08-06 */
func TestClearByRoleRemovesAll(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	repo := kitrepository.SysRolePermisRepo(kitrepository.DBManager)
	r1, r2 := seedRole(t, ctx, `role1`, `角色1`), seedRole(t, ctx, `role2`, `角色2`)
	for i, roleId := range []string{r1, r1, r1, r2} {
		if err := repo.Add(ctx, &kitrepository.SysRolePermis{RoleId: roleId, MenuId: `menu` + string(rune('a'+i)), ResourceType: 1}); err != nil {
			t.Fatalf(`写入授权失败: %v`, err)
		}
	}
	if res := morekit.ManSysRolePermisService().ClearByRole(ctx, r1); res.Code != 1 {
		t.Fatalf(`清空失败: %s`, res.Message)
	}
	left, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: r1})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(left) != 0 {
		t.Fatalf(`role1 应清空，剩余 %d 条`, len(left))
	}
	other, err := repo.GetList(ctx, kitrepository.SysRolePermisDto{RoleId: r2})
	if err != nil || len(other) != 1 {
		t.Fatalf(`role2 不得受影响: len=%d err=%v`, len(other), err)
	}
}

/** TestEnsureRoleMenuGrantsIdempotent 默认授权回填：首轮补菜单、第二轮为零，且行数与菜单数一致 by:Leftyer dt:2024-08-06 */
func TestEnsureRoleMenuGrantsIdempotent(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	if err := kitrepository.SysActionRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysAction{ActCode: `VIEW`, ActName: `查看`, BitFlag: 1}); err != nil {
		t.Fatalf(`写入动作失败: %v`, err)
	}
	for i, cateType := range []int{1, 3} {
		if err := kitrepository.SysCategoryRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysCategory{Title: `菜单` + string(rune('A'+i)), CategoryType: cateType, CategoryStatus: 1}); err != nil {
			t.Fatalf(`写入分类失败: %v`, err)
		}
	}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(ctx, &kitrepository.SysRole{RoleCode: `role1`, RoleName: `角色1`}); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	first, err := morekit.EnsureRoleMenuGrants(ctx)
	if err != nil {
		t.Fatalf(`首轮回填失败: %v`, err)
	}
	if first != 2 {
		t.Fatalf(`两个菜单应对应 2 条授权，实际 %d`, first)
	}
	second, err := morekit.EnsureRoleMenuGrants(ctx)
	if err != nil {
		t.Fatalf(`二轮回填失败: %v`, err)
	}
	if second != 0 {
		t.Fatalf(`回填必须幂等，第二轮实际补了 %d 条`, second)
	}
}

/** TestAuthzRejectWithoutIdentity 无身份快照且非系统上下文时，各域受保护写方法必须一律拒绝 by:Leftyer dt:2024-08-06 */
func TestAuthzRejectWithoutIdentity(t *testing.T) {
	/** withServiceDB 已清空全局快照，此处不能并行，否则包级快照会互相污染 by:Leftyer dt:2024-08-06 */
	withServiceDB(t)
	ctx := context.Background()
	cases := []struct {
		name string
		call func() kitutility.APIResult
	}{
		{`AddSysUser`, func() kitutility.APIResult {
			return morekit.ManSysUserService().AddSysUser(ctx, kitrepository.SysUserDto{AccountNo: `deny1`})
		}},
		{`BatchRemoveSysUser`, func() kitutility.APIResult { return morekit.ManSysUserService().BatchRemoveSysUser(ctx, []string{`x`}) }},
		{`AddSysRole`, func() kitutility.APIResult {
			return morekit.ManSysRoleService().AddSysRole(ctx, kitrepository.SysRoleDto{RoleCode: `deny1`})
		}},
		{`AddSysAction`, func() kitutility.APIResult {
			return morekit.ManSysActionService().AddSysAction(ctx, kitrepository.SysActionDto{ActCode: `DENY`})
		}},
		{`AddSysCategory`, func() kitutility.APIResult {
			return morekit.ManSysCategoryService().AddSysCategory(ctx, kitrepository.SysCategoryDto{Title: `deny`})
		}},
		{`AddSysDict`, func() kitutility.APIResult {
			return morekit.ManSysDictService().AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `deny`, DicVal: `deny`})
		}},
		{`AddSysOrg`, func() kitutility.APIResult {
			return morekit.ManSysOrgService().AddSysOrg(ctx, kitrepository.SysOrgDto{OrgName: `deny`})
		}},
		{`BatchAddSysRolePermis`, func() kitutility.APIResult {
			return morekit.ManSysRolePermisService().BatchAddSysRolePermis(ctx, []kitrepository.SysRolePermisDto{{RoleId: `r`, MenuId: `m`}})
		}},
		{`ClearByRole`, func() kitutility.APIResult { return morekit.ManSysRolePermisService().ClearByRole(ctx, `r`) }},
		{`ReplaceRolePermis`, func() kitutility.APIResult {
			return morekit.ManSysRolePermisService().ReplaceRolePermis(ctx, `r`, nil)
		}},
		{`BindUserOrgRoles`, func() kitutility.APIResult {
			return morekit.ManSysUserOrgRoleService().BindUserOrgRoles(ctx, `u`, nil, nil)
		}},
		{`EditSysLog`, func() kitutility.APIResult {
			return morekit.ManSysLogService().EditSysLog(ctx, kitrepository.SysLogDto{Id: `x`})
		}},
		{`RemoveSysLog`, func() kitutility.APIResult { return morekit.ManSysLogService().RemoveSysLog(ctx, `x`) }},
		{`BatchRemoveSysLog`, func() kitutility.APIResult { return morekit.ManSysLogService().BatchRemoveSysLog(ctx, []string{`x`}) }},
		{`AddBizApprovalFlow`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowService().AddBizApprovalFlow(ctx, kitrepository.BizApprovalFlowDto{FlowName: `deny`})
		}},
		{`EditBizApprovalFlow`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowService().EditBizApprovalFlow(ctx, kitrepository.BizApprovalFlowDto{Id: `x`, FlowName: `deny`})
		}},
		{`RemoveBizApprovalFlow`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowService().RemoveBizApprovalFlow(ctx, `x`)
		}},
		{`BatchRemoveBizApprovalFlow`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowService().BatchRemoveBizApprovalFlow(ctx, []string{`x`})
		}},
		{`SaveApprovalFlow`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowService().SaveApprovalFlow(ctx, kitrepository.BizApprovalFlowDto{FlowName: `deny`, OrgId: `o`, BizType: 1, FlowType: 1}, nil)
		}},
		{`AddBizApprovalFlowNode`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowNodeService().AddBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{FlowId: `f`, NodeName: `deny`})
		}},
		{`EditBizApprovalFlowNode`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowNodeService().EditBizApprovalFlowNode(ctx, kitrepository.BizApprovalFlowNodeDto{Id: `x`, NodeName: `deny`})
		}},
		{`RemoveBizApprovalFlowNode`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowNodeService().RemoveBizApprovalFlowNode(ctx, `x`)
		}},
		{`BatchRemoveBizApprovalFlowNode`, func() kitutility.APIResult {
			return morekit.ManBizApprovalFlowNodeService().BatchRemoveBizApprovalFlowNode(ctx, []string{`x`})
		}},
		{`EditSysUser`, func() kitutility.APIResult {
			return morekit.ManSysUserService().EditSysUser(ctx, kitrepository.SysUserDto{Id: `x`, AccountNo: `deny`})
		}},
		{`RemoveSysUser`, func() kitutility.APIResult { return morekit.ManSysUserService().RemoveSysUser(ctx, `x`) }},
		{`EditSysRole`, func() kitutility.APIResult {
			return morekit.ManSysRoleService().EditSysRole(ctx, kitrepository.SysRoleDto{Id: `x`, RoleCode: `deny`})
		}},
		{`RemoveSysRole`, func() kitutility.APIResult { return morekit.ManSysRoleService().RemoveSysRole(ctx, `x`) }},
		{`BatchRemoveSysRole`, func() kitutility.APIResult { return morekit.ManSysRoleService().BatchRemoveSysRole(ctx, []string{`x`}) }},
		{`EditSysAction`, func() kitutility.APIResult {
			return morekit.ManSysActionService().EditSysAction(ctx, kitrepository.SysActionDto{Id: `x`, ActCode: `DENY`})
		}},
		{`RemoveSysAction`, func() kitutility.APIResult { return morekit.ManSysActionService().RemoveSysAction(ctx, `x`) }},
		{`BatchRemoveSysAction`, func() kitutility.APIResult {
			return morekit.ManSysActionService().BatchRemoveSysAction(ctx, []string{`x`})
		}},
		{`EditSysCategory`, func() kitutility.APIResult {
			return morekit.ManSysCategoryService().EditSysCategory(ctx, kitrepository.SysCategoryDto{Id: `x`, Title: `deny`})
		}},
		{`RemoveSysCategory`, func() kitutility.APIResult { return morekit.ManSysCategoryService().RemoveSysCategory(ctx, `x`) }},
		{`BatchRemoveSysCategory`, func() kitutility.APIResult {
			return morekit.ManSysCategoryService().BatchRemoveSysCategory(ctx, []string{`x`})
		}},
		{`EditSysDict`, func() kitutility.APIResult {
			return morekit.ManSysDictService().EditSysDict(ctx, kitrepository.SysDictDto{Id: `x`, Dickey: `deny`})
		}},
		{`RemoveSysDict`, func() kitutility.APIResult { return morekit.ManSysDictService().RemoveSysDict(ctx, `x`) }},
		{`BatchRemoveSysDict`, func() kitutility.APIResult { return morekit.ManSysDictService().BatchRemoveSysDict(ctx, []string{`x`}) }},
		{`EditSysOrg`, func() kitutility.APIResult {
			return morekit.ManSysOrgService().EditSysOrg(ctx, kitrepository.SysOrgDto{Id: `x`, OrgName: `deny`})
		}},
		{`RemoveSysOrg`, func() kitutility.APIResult { return morekit.ManSysOrgService().RemoveSysOrg(ctx, `x`) }},
		{`BatchRemoveSysOrg`, func() kitutility.APIResult { return morekit.ManSysOrgService().BatchRemoveSysOrg(ctx, []string{`x`}) }},
		{`AddSysRolePermis`, func() kitutility.APIResult {
			return morekit.ManSysRolePermisService().AddSysRolePermis(ctx, kitrepository.SysRolePermisDto{RoleId: `r`, MenuId: `m`})
		}},
		{`EditSysRolePermis`, func() kitutility.APIResult {
			return morekit.ManSysRolePermisService().EditSysRolePermis(ctx, kitrepository.SysRolePermisDto{Id: `x`, DataScope: 3})
		}},
		{`RemoveSysRolePermis`, func() kitutility.APIResult { return morekit.ManSysRolePermisService().RemoveSysRolePermis(ctx, `x`) }},
		{`BatchRemoveSysRolePermis`, func() kitutility.APIResult {
			return morekit.ManSysRolePermisService().BatchRemoveSysRolePermis(ctx, []string{`x`})
		}},
		{`AddSysUserOrgRole`, func() kitutility.APIResult {
			return morekit.ManSysUserOrgRoleService().AddSysUserOrgRole(ctx, kitrepository.SysUserOrgRoleDto{UserId: `u`})
		}},
		{`EditSysUserOrgRole`, func() kitutility.APIResult {
			return morekit.ManSysUserOrgRoleService().EditSysUserOrgRole(ctx, kitrepository.SysUserOrgRoleDto{Id: `x`})
		}},
		{`RemoveSysUserOrgRole`, func() kitutility.APIResult { return morekit.ManSysUserOrgRoleService().RemoveSysUserOrgRole(ctx, `x`) }},
		{`BatchRemoveSysUserOrgRole`, func() kitutility.APIResult {
			return morekit.ManSysUserOrgRoleService().BatchRemoveSysUserOrgRole(ctx, []string{`x`})
		}},
		{`ClearByUser`, func() kitutility.APIResult { return morekit.ManSysUserOrgRoleService().ClearByUser(ctx, `u`) }},
	}
	for _, c := range cases {
		res := c.call()
		if res.Code == 1 {
			t.Fatalf(`%s 在无身份时必须拒绝，实际放行`, c.name)
		}
		if !strings.Contains(res.Message, `未登录或会话已失效`) {
			t.Fatalf(`%s 拒绝文案应为未登录，实际 %s`, c.name, res.Message)
		}
	}
}

/** TestAuthzRejectSeedWithoutIdentity 种子重置两个导出入口都必须拒绝无身份调用 by:Leftyer dt:2024-08-06 */
func TestAuthzRejectSeedWithoutIdentity(t *testing.T) {
	withServiceDB(t)
	ctx := context.Background()
	if _, err := morekit.SeedModuleReset(ctx, kitrepository.DBManager, []string{`moreDict`}); err == nil || !strings.Contains(err.Error(), `未登录或会话已失效`) {
		t.Fatalf(`SeedModuleReset 应拒绝，实际 %v`, err)
	}
	if _, err := morekit.SeedModuleResetWith(ctx, kitrepository.DBManager, []string{`moreDict`}, nil); err == nil || !strings.Contains(err.Error(), `未登录或会话已失效`) {
		t.Fatalf(`SeedModuleResetWith 应拒绝，实际 %v`, err)
	}
}

/** TestAuthzRejectMissingPermis 有身份但权限项不含目标时按缺权拒绝，不能退化成未登录 by:Leftyer dt:2024-08-06 */
func TestAuthzRejectMissingPermis(t *testing.T) {
	withServiceDB(t)
	user := &kitrepository.SysUserQuery{Id: `u-no-permis`, AccountType: 2}
	ctx := kitrepository.WithCurrentUser(context.Background(), user)
	res := morekit.ManSysDictService().AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `k1`, DicVal: `v1`})
	if res.Code == 1 || !strings.Contains(res.Message, `当前账号没有该操作的授权`) {
		t.Fatalf(`应报缺权，实际 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestAuthzPassWithMatchedPermis 权限项命中 MenuTag|ActionCode 时放行 by:Leftyer dt:2024-08-06 */
func TestAuthzPassWithMatchedPermis(t *testing.T) {
	withServiceDB(t)
	sysCtx := kitrepository.SystemContext(context.Background())
	act := &kitrepository.SysAction{ActCode: `ADD`, ActName: `新增`, BitFlag: 1}
	if err := kitrepository.SysActionRepo(kitrepository.DBManager).Add(sysCtx, act); err != nil {
		t.Fatalf(`写入动作失败: %v`, err)
	}
	cat := &kitrepository.SysCategory{Title: `字典`, Tag: `DictInfoView`, CategoryType: 1, CategoryStatus: 1}
	if err := kitrepository.SysCategoryRepo(kitrepository.DBManager).Add(sysCtx, cat); err != nil {
		t.Fatalf(`写入分类失败: %v`, err)
	}
	role := &kitrepository.SysRole{RoleCode: `editor`, RoleName: `编辑`}
	if err := kitrepository.SysRoleRepo(kitrepository.DBManager).Add(sysCtx, role); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}
	permis := &kitrepository.SysRolePermis{RoleId: role.Id, MenuId: cat.Id, ActionId: act.Id, ResourceType: 1}
	if err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).Add(sysCtx, permis); err != nil {
		t.Fatalf(`写入授权失败: %v`, err)
	}
	bind := &kitrepository.SysUserOrgRole{UserId: `u-granted`, RoleId: role.Id}
	if err := kitrepository.SysUserOrgRoleRepo(kitrepository.DBManager).Add(sysCtx, bind); err != nil {
		t.Fatalf(`写入用户角色失败: %v`, err)
	}
	user := &kitrepository.SysUserQuery{Id: `u-granted`, AccountType: 2}
	ctx := kitrepository.WithCurrentUser(context.Background(), user)
	if res := morekit.ManSysDictService().AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `k2`, DicVal: `v2`}); res.Code != 1 {
		t.Fatalf(`命中权限应放行，实际 %s`, res.Message)
	}
}

/** TestAuthzPassWithSystemContext 系统上下文标记放行受保护写方法 by:Leftyer dt:2024-08-06 */
func TestAuthzPassWithSystemContext(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	if res := morekit.ManSysDictService().AddSysDict(ctx, kitrepository.SysDictDto{Dickey: `k3`, DicVal: `v3`}); res.Code != 1 {
		t.Fatalf(`系统上下文应放行，实际 %s`, res.Message)
	}
}

/** TestAuthzRejectRequireRootForNormalUser 破坏性初始化对普通用户只认超级管理员 by:Leftyer dt:2024-08-06 */
func TestAuthzRejectRequireRootForNormalUser(t *testing.T) {
	withServiceDB(t)
	user := &kitrepository.SysUserQuery{Id: `u-normal`, AccountType: 2}
	ctx := kitrepository.WithCurrentUser(context.Background(), user)
	if err := morekit.RequireRootOrSystem(ctx); err == nil || !strings.Contains(err.Error(), `仅超级管理员`) {
		t.Fatalf(`普通用户应被拒，实际 %v`, err)
	}
}

/** TestUpPwdKeepsCurrentUserSnapshot 改密后全局快照必须保留，否则桌面端后续写操作全部被拒 by:Leftyer dt:2024-08-06 */
func TestUpPwdKeepsCurrentUserSnapshot(t *testing.T) {
	withServiceDB(t)
	sysCtx := kitrepository.SystemContext(context.Background())
	hash, err := kitencryption.BcryptHash(`old-pwd-123`)
	if err != nil {
		t.Fatalf(`生成口令失败: %v`, err)
	}
	user := &kitrepository.SysUser{AccountNo: `pwd-user`, AccountPwd: hash, AccountType: 2}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(sysCtx, user); err != nil {
		t.Fatalf(`写入用户失败: %v`, err)
	}
	kitrepository.SetCurrentUserInfo(&kitrepository.SysUserQuery{Id: user.Id, AccountType: 2})
	t.Cleanup(func() { kitrepository.SetCurrentUserInfo(nil) })
	if res := morekit.ManSysService().UpPwd(sysCtx, user.Id, `old-pwd-123`, `new-pwd-456`); res.Code != 1 {
		t.Fatalf(`改密失败: %s`, res.Message)
	}
	if kitrepository.GetCurrentUserInfo() == nil {
		t.Fatalf(`改密不得清空全局快照`)
	}
	res := morekit.ManSysDictService().AddSysDict(context.Background(), kitrepository.SysDictDto{Dickey: `k4`, DicVal: `v4`})
	if strings.Contains(res.Message, `未登录或会话已失效`) {
		t.Fatalf(`改密后写操作不应报未登录，实际 %s`, res.Message)
	}
}

/** TestSystemContextIgnoresGlobalSnapshot 系统上下文只认 ctx，不得继承进程级登录快照；非系统上下文仍保留桌面端兜底 by:Leftyer dt:2024-08-06 */
func TestSystemContextIgnoresGlobalSnapshot(t *testing.T) {
	prev := kitrepository.GetCurrentUserInfo()
	kitrepository.SetCurrentUserInfo(&kitrepository.SysUserQuery{Id: `global-user`, AccountNo: `global-user`, AccountType: 1})
	t.Cleanup(func() { kitrepository.SetCurrentUserInfo(prev) })
	if u := kitrepository.CurrentUser(kitrepository.SystemContext(context.Background())); u != nil {
		t.Fatalf(`系统上下文继承了全局快照: %s`, u.Id)
	}
	if u := kitrepository.CurrentUser(context.Background()); u == nil || u.Id != `global-user` {
		t.Fatalf(`非系统上下文应保留全局兜底，实际 %v`, u)
	}
}

/** TestReadGatesDegradeAndReject 读接口分级：无角色人员列表降级为本人并打码，日志与角色直接拒绝 by:Leftyer dt:2024-08-06 */
func TestReadGatesDegradeAndReject(t *testing.T) {
	withServiceDB(t)
	sysCtx := kitrepository.SystemContext(context.Background())
	user := &kitrepository.SysUser{AccountNo: `gate-user`, Phone: `13800001111`, AccountType: 3}
	if err := kitrepository.SysUserRepo(kitrepository.DBManager).Add(sysCtx, user); err != nil {
		t.Fatalf(`写入用户失败: %v`, err)
	}
	me := kitrepository.WithCurrentUser(context.Background(), &kitrepository.SysUserQuery{Id: user.Id, AccountNo: `gate-user`, AccountType: 3})
	res := morekit.ManSysUserService().GetSysUserList(me, kitrepository.SysUserQuery{})
	if res.Code != 1 {
		t.Fatalf(`人员列表降级失败: %s`, res.Message)
	}
	list, ok := res.Data.([]kitrepository.SysUserDto)
	if !ok || len(list) != 1 || list[0].Id != user.Id || list[0].Phone != `138****1111` {
		t.Fatalf(`降级结果不符合预期: %+v`, res.Data)
	}
	if r := morekit.ManSysLogService().GetSysLogPage(me, kitrepository.SysLogQuery{}); r.Code != 0 {
		t.Fatalf(`日志读应被拒，实际 Code=%v`, r.Code)
	}
	if r := morekit.ManSysRoleService().GetSysRoleList(me, kitrepository.SysRoleQuery{}); r.Code != 0 {
		t.Fatalf(`角色读应被拒，实际 Code=%v`, r.Code)
	}
	if r := morekit.ManSysRolePermisService().GetSysRolePermisPage(me, kitrepository.SysRolePermisQuery{}); r.Code != 0 {
		t.Fatalf(`权限矩阵读应被拒，实际 Code=%v`, r.Code)
	}
}
