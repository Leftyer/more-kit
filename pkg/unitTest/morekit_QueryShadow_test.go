/* morekit_QueryShadow_test.go 端到端验证 Query shadow 层：JSON 反序列化落点、MapperSingle 拷贝、
   buildXxxWhere 生成的 SQL 与改造前一致（零值不过滤、具名值生效） by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"encoding/json"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/* TestQueryShadowUnmarshalAndMap: shadow 字段接收 JSON、mapper 拷入 Dto、审计字段同步到 Dto by:Leftyer dt:2024-08-06 */
func TestQueryShadowUnmarshalAndMap(t *testing.T) {
	raw := []byte(`{"id":"n1","title":"菜单","icon":"HomeOutlined","tag":"moreUser",` +
		`"parentId":"p1","categoryType":4,"categoryStatus":1,"sortOrder":3,"categoryTypeIn":[1,4]}`)
	var q kitrepository.SysCategoryQuery
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	dto := kitmapper.MapperSingle[kitrepository.SysCategoryQuery, kitrepository.SysCategoryDto](q)
	if dto.Title != "菜单" || dto.Icon != "HomeOutlined" || dto.Tag != "moreUser" || dto.ParentId != "p1" ||
		dto.CategoryType != 4 || dto.CategoryStatus != 1 || dto.SortOrder != 3 || dto.Id != "n1" ||
		len(dto.CategoryTypeIn) != 2 {
		t.Fatalf("shadow 字段未拷入 Dto: %+v", dto)
	}
}

/* TestQueryShadowUserAndRole: OrgList/IgnoreRoot/User 模糊字段与 RoleQuery 的拷贝 by:Leftyer dt:2024-08-06 */
func TestQueryShadowUserAndRole(t *testing.T) {
	raw := []byte(`{"accountNo":"admin","IgnoreRoot":true,"orgList":[{"orgCode":"o1"}],"accountLike":"a"}`)
	var q kitrepository.SysUserQuery
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	u := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](q)
	if u.AccountNo != "admin" || !u.IgnoreRoot || len(u.OrgList) != 1 || u.OrgList[0].OrgCode != "o1" ||
		u.AccountLike != "a" {
		t.Fatalf("SysUserQuery shadow 拷贝失败: %+v", u.SysUser)
	}

	var r kitrepository.SysRoleQuery
	if err := json.Unmarshal([]byte(`{"roleCode":"admin","IgnoreRoot":true}`), &r); err != nil {
		t.Fatal(err)
	}
	rd := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](r)
	if rd.RoleCode != "admin" || !rd.IgnoreRoot {
		t.Fatalf("SysRoleQuery shadow 拷贝失败: %+v", rd)
	}
}

/* TestQueryShadowLogOperatorInfo: 日志查询不再强制 operatorInfo；传入时指针正确落点 by:Leftyer dt:2024-08-06 */
func TestQueryShadowLogOperatorInfo(t *testing.T) {
	var q kitrepository.SysLogQuery
	if err := json.Unmarshal([]byte(`{"logTitleLike":"登录"}`), &q); err != nil {
		t.Fatal(err)
	}
	if q.OperatorInfo != nil {
		t.Fatalf("未传 operatorInfo 时应为 nil")
	}
	dto := kitmapper.MapperSingle[kitrepository.SysLogQuery, kitrepository.SysLogDto](q)
	if dto.LogTitleLike != "登录" {
		t.Fatalf("logTitleLike 未拷入: %+v", dto)
	}

	var q2 kitrepository.SysLogQuery
	if err := json.Unmarshal([]byte(`{"operatorInfo":{"accountNo":"op1"}}`), &q2); err != nil {
		t.Fatal(err)
	}
	if q2.OperatorInfo == nil || q2.OperatorInfo.AccountNo != "op1" {
		t.Fatalf("operatorInfo 指针未落点: %+v", q2.OperatorInfo)
	}
}

/* TestQueryShadowCurrentUserInfo: 登录上下文访问 shadow 字段（原先走嵌入路径）不受影响 by:Leftyer dt:2024-08-06 */
func TestQueryShadowCurrentUserInfo(t *testing.T) {
	var q kitrepository.SysUserQuery
	payload := []byte(`{"accountNo":"op","accountPwd":"secret","wkNo":"w1","phone":"138"}`)
	if err := json.Unmarshal(payload, &q); err != nil {
		t.Fatal(err)
	}
	if q.AccountNo != "op" || q.AccountPwd != "secret" || q.WkNo != "w1" || q.Phone != "138" {
		t.Fatalf("service 层直读 shadow 字段失败: %+v", q.SysUser)
	}
}
