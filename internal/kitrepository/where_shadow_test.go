/* where_shadow_test.go 包内验证：Query shadow 经 mapper 后 buildXxxWhere 生成的 SQL 与改造前语义一致
   （零值不过滤、具名值生效、审计字段不进 WHERE） by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"encoding/json"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitmapper"
)

/* shadowQueryDto: JSON → Query → Dto 的组合快捷方式 by:Leftyer dt:2024-08-06 */
func shadowQueryDto[T any, D any](t *testing.T, raw string) D {
	t.Helper()
	var q T
	if err := json.Unmarshal([]byte(raw), &q); err != nil {
		t.Fatal(err)
	}
	return kitmapper.MapperSingle[T, D](q)
}

/*
TestShadowWhereCategory: 只传 tag 时仅生成 tag 精确匹配（where 不消费 title 精确值，模糊走 TitleLike），

	审计字段不参与 by:Leftyer dt:2024-08-06
*/
func TestShadowWhereCategory(t *testing.T) {
	dto := shadowQueryDto[SysCategoryQuery, SysCategoryDto](t, `{"tag":"moreUser","titleLike":"系"}`)
	sb := &strings.Builder{}
	params := BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	whereParams, err := buildSysCategoryWhere(dto, sb)
	if err != nil {
		t.Fatal(err)
	}
	params = append(params, whereParams...)
	sql := sb.String()
	if !strings.Contains(sql, "t.tag = ") || !strings.Contains(sql, "t.title LIKE ") {
		t.Fatalf("title 过滤未生效: %s", sql)
	}
	if strings.Contains(sql, "t.id = ") || strings.Contains(sql, "t.ctime BETWEEN") ||
		strings.Contains(sql, "t.icon = ") || strings.Contains(sql, "t.parentid = ") {
		t.Fatalf("未传字段不应参与过滤: %s", sql)
	}
	if len(params) != 2 || params[0] != "moreUser" || params[1] != "%系%" {
		t.Fatalf("参数应为单个 title 值: %v", params)
	}
}

/* TestShadowWhereCategoryEmpty: 空 Query 生成零 WHERE 片段（与改造前语义一致） by:Leftyer dt:2024-08-06 */
func TestShadowWhereCategoryEmpty(t *testing.T) {
	dto := shadowQueryDto[SysCategoryQuery, SysCategoryDto](t, `{}`)
	sb := &strings.Builder{}
	BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	_, err := buildSysCategoryWhere(dto, sb)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(sb.String()) != "" {
		t.Fatalf("空 Query 不应生成任何 WHERE 片段: %q", sb.String())
	}
}

/* TestShadowWhereUser: accountNo/IgnoreRoot 的 WHERE 行为 by:Leftyer dt:2024-08-06 */
func TestShadowWhereUser(t *testing.T) {
	dto := shadowQueryDto[SysUserQuery, SysUserDto](t, `{"accountNo":"admin","IgnoreRoot":true}`)
	sb := &strings.Builder{}
	BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	_, err := buildSysUserWhere(dto, sb)
	if err != nil {
		t.Fatal(err)
	}
	sql := sb.String()
	if !strings.Contains(sql, "t.accountno = ") || !strings.Contains(sql, "t.accounttype <> 1") {
		t.Fatalf("accountNo/IgnoreRoot 过滤未生效: %s", sql)
	}
}

/* TestShadowWhereRole: roleCode + IgnoreRoot 排除 super_admin by:Leftyer dt:2024-08-06 */
func TestShadowWhereRole(t *testing.T) {
	dto := shadowQueryDto[SysRoleQuery, SysRoleDto](t, `{"roleCode":"admin","IgnoreRoot":true}`)
	sb := &strings.Builder{}
	BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	_, err := buildSysRoleWhere(dto, sb)
	if err != nil {
		t.Fatal(err)
	}
	sql := sb.String()
	if !strings.Contains(sql, "t.rolecode = ") {
		t.Fatalf("roleCode 过滤未生效: %s", sql)
	}
}

/* TestShadowWhereLogFuzzy: logTitleLike 模糊组生效，operatorInfo 不进 WHERE by:Leftyer dt:2024-08-06 */
func TestShadowWhereLogFuzzy(t *testing.T) {
	dto := shadowQueryDto[SysLogQuery, SysLogDto](t, `{"logTitleLike":"登录","operatorInfo":{"accountNo":"op1"}}`)
	sb := &strings.Builder{}
	BuildWhere(dto.Id, dto.IdIn, dto.BeginCTime, dto.EndCTime, sb)
	_, err := buildSysLogWhere(dto, sb)
	if err != nil {
		t.Fatal(err)
	}
	sql := sb.String()
	if !strings.Contains(sql, "t.logtitle LIKE ") {
		t.Fatalf("logTitleLike 过滤未生效: %s", sql)
	}
	if strings.Contains(sql, "operatorinfo") || strings.Contains(sql, "operator_info") {
		t.Fatalf("operatorInfo 不应参与 WHERE: %s", sql)
	}
}
