/* morekit_Service_BlankAndDesc_test.go 空白入参、空根后代遍历与保留角色编码守卫的用例 by:Leftyer dt:2026-12-04 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestAddSysOrgRejectsBlank 全空格的组织编码/名称必须被拒，不能落成空白行 */
func TestAddSysOrgRejectsBlank(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	res := morekit.ManSysOrgService().AddSysOrg(ctx, kitrepository.SysOrgDto{
		SysOrg: kitrepository.SysOrg{OrgCode: "   ", OrgName: "  ", SortOrder: 1},
	})
	if res.Code != 0 || res.Message != "组织编码不能为空" {
		t.Fatalf("空白编码应被拒，实际 code=%v msg=%s", res.Code, res.Message)
	}
	res = morekit.ManSysOrgService().AddSysOrg(ctx, kitrepository.SysOrgDto{
		SysOrg: kitrepository.SysOrg{OrgCode: "ORG-BLANK", OrgName: "  ", SortOrder: 1},
	})
	if res.Code != 0 || res.Message != "组织名称不能为空" {
		t.Fatalf("空白名称应被拒，实际 code=%v msg=%s", res.Code, res.Message)
	}
}

/* TestEditSysOrgKeepsTrimmed 编辑时首尾空白被去掉后落库 */
func TestEditSysOrgKeepsTrimmed(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	org := kitSeedOrg(t, "ORG-T", "")
	dto := kitrepository.SysOrgDto{SysOrg: kitrepository.SysOrg{OrgCode: " ORG-T ", OrgName: " 新名 ", SortOrder: 1}}
	dto.Id = org.Id
	if res := morekit.ManSysOrgService().EditSysOrg(ctx, dto); res.Code != 1 {
		t.Fatalf("编辑应成功，实际 code=%v msg=%s", res.Code, res.Message)
	}
	saved, err := kitrepository.SysOrgRepo(kitrepository.DBManager).GetSingle(ctx, kitrepository.SysOrgDto{Id: org.Id})
	if err != nil {
		t.Fatalf("回读失败: %v", err)
	}
	if saved.OrgCode != "ORG-T" || saved.OrgName != "新名" {
		t.Fatalf("首尾空白未去掉: %q %q", saved.OrgCode, saved.OrgName)
	}
}

/* TestAddSysCategoryRejectsBlank 空白分类名/图标/标识都要拦下 */
func TestAddSysCategoryRejectsBlank(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	cases := []struct {
		dto kitrepository.SysCategoryDto
		msg string
	}{
		{kitrepository.SysCategoryDto{SysCategory: kitrepository.SysCategory{Title: " ", Icon: "i", Tag: "t"}}, "分类名称不能为空"},
		{kitrepository.SysCategoryDto{SysCategory: kitrepository.SysCategory{Title: "t", Icon: " ", Tag: "t"}}, "分类图标不能为空"},
		{kitrepository.SysCategoryDto{SysCategory: kitrepository.SysCategory{Title: "t", Icon: "i", Tag: " "}}, "分类标识Tag不能为空"},
	}
	for _, c := range cases {
		if res := morekit.ManSysCategoryService().AddSysCategory(ctx, c.dto); res.Code != 0 || res.Message != c.msg {
			t.Fatalf("期望 %s，实际 code=%v msg=%s", c.msg, res.Code, res.Message)
		}
	}
}

/* TestGetDescendantOrgIdsEmptyRoot 空根 id 不得返回空串元素，也不得把整棵树当后代 */
func TestGetDescendantOrgIdsEmptyRoot(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	kitSeedOrg(t, "ROOT-1", "")
	ids, err := morekit.GetDescendantOrgIds(ctx, "  ")
	if err != nil {
		t.Fatalf("空根不应报错: %v", err)
	}
	if len(ids) != 0 {
		t.Fatalf("空根应返回空列表，实际 %v", ids)
	}
}

/* TestEditSysRoleKeepsRootCode 保留角色不允许改 rolecode，否则改完就能删掉管理员角色 */
func TestEditSysRoleKeepsRootCode(t *testing.T) {
	ctx := context.Background()
	withServiceDB(t)
	repo := kitrepository.SysRoleRepo(kitrepository.DBManager)
	role := &kitrepository.SysRole{RoleCode: "super_admin", RoleName: "超级管理员", SortOrder: 1}
	if err := repo.Add(ctx, role); err != nil {
		t.Fatalf("写入角色失败: %v", err)
	}
	dto := kitrepository.SysRoleDto{SysRole: kitrepository.SysRole{RoleCode: "normal", RoleName: "改个名", SortOrder: 1}}
	dto.Id = role.Id
	if res := morekit.ManSysRoleService().EditSysRole(ctx, dto); res.Code != 0 || res.Message != "系统保留角色的角色编码不允许修改" {
		t.Fatalf("保留角色改编码应被拒，实际 code=%v msg=%s", res.Code, res.Message)
	}
	/* 只改名不动编码要放行 */
	dto.RoleCode = "super_admin"
	if res := morekit.ManSysRoleService().EditSysRole(ctx, dto); res.Code != 1 {
		t.Fatalf("仅改名应成功，实际 code=%v msg=%s", res.Code, res.Message)
	}
}
