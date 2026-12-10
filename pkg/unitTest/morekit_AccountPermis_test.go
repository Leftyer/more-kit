/** morekit_AccountPermis_test.go 账号重名与授权重复校验用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestEditSysUserRejectsDuplicatedAccount 改账号撞到别人要拒绝，否则两条同账号记录只有一条能登录 by:Leftyer dt:2024-08-06 */
func TestEditSysUserRejectsDuplicatedAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	kitSeedUser(t, `leftyer`)
	other := kitSeedUser(t, `other`)

	res := morekit.ManSysUserService().EditSysUser(ctx, kitrepository.SysUserDto{Id: other.Id, AccountNo: `leftyer`, IsActive: 1})
	if res.Code != 0 || !strings.Contains(res.Message, `账号已存在`) {
		t.Fatalf(`期望拒绝重名，实得 code=%v msg=%s`, res.Code, res.Message)
	}
}

/** TestEditSysUserAcceptsOwnAccount 账号名保持自身原值不算重名，其余字段照常落库 by:Leftyer dt:2024-08-06 */
func TestEditSysUserAcceptsOwnAccount(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	user := kitSeedUser(t, `leftyer`)

	res := morekit.ManSysUserService().EditSysUser(ctx, kitrepository.SysUserDto{Id: user.Id, AccountNo: `leftyer`, IsActive: 1, Remark: `本人保存`})
	if res.Code != 1 {
		t.Fatalf(`期望保存成功，实得 msg=%s`, res.Message)
	}
	back, err := kitrepository.SysUserRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysUserDto{Id: user.Id})
	if err != nil {
		t.Fatalf(`回读失败: %v`, err)
	}
	if back.Remark != `本人保存` {
		t.Fatalf(`备注未落库: %q`, back.Remark)
	}
}

/** TestAddSysRolePermisRejectsDuplicate 同角色同菜单同操作只能一条，重复插会让权限计数翻倍 by:Leftyer dt:2024-08-06 */
func TestAddSysRolePermisRejectsDuplicate(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	roleId := seedRole(t, ctx, `role1`, `角色1`)
	svc := morekit.ManSysRolePermisService()
	dto := kitrepository.SysRolePermisDto{RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1}
	if res := svc.AddSysRolePermis(ctx, dto); res.Code != 1 {
		t.Fatalf(`首次新增失败: %s`, res.Message)
	}
	res := svc.AddSysRolePermis(ctx, dto)
	if res.Code != 0 || !strings.Contains(res.Message, `不能重复添加`) {
		t.Fatalf(`期望拒绝重复授权，实得 code=%v msg=%s`, res.Code, res.Message)
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(list) != 1 {
		t.Fatalf(`期望仅 1 条授权，实得 %d 条`, len(list))
	}
}

/** TestBatchAddSysRolePermisDedups 批内重复与库内已有都要跳过，只写真正新增的条数 by:Leftyer dt:2024-08-06 */
func TestBatchAddSysRolePermisDedups(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	roleId := seedRole(t, ctx, `role1`, `角色1`)
	svc := morekit.ManSysRolePermisService()
	if res := svc.AddSysRolePermis(ctx, kitrepository.SysRolePermisDto{
		RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1,
	}); res.Code != 1 {
		t.Fatalf(`预置授权失败: %s`, res.Message)
	}
	res := svc.BatchAddSysRolePermis(ctx, []kitrepository.SysRolePermisDto{
		{RoleId: roleId, MenuId: `menu1`, ActionId: `act1`, ResourceType: 1}, /** 库内已有 */
		{RoleId: roleId, MenuId: `menu2`, ActionId: ``, ResourceType: 1},     /** 新增 */
		{RoleId: roleId, MenuId: `menu2`, ActionId: ``, ResourceType: 1},     /** 批内重复 */
	})
	if res.Code != 1 || !strings.Contains(res.Message, `共 1 条`) {
		t.Fatalf(`期望仅新增 1 条，实得 code=%v msg=%s`, res.Code, res.Message)
	}
	list, err := kitrepository.SysRolePermisRepo(kitrepository.DBManager).GetList(ctx, kitrepository.SysRolePermisDto{RoleId: roleId})
	if err != nil {
		t.Fatalf(`查询失败: %v`, err)
	}
	if len(list) != 2 {
		t.Fatalf(`期望库内共 2 条授权，实得 %d 条`, len(list))
	}
}
