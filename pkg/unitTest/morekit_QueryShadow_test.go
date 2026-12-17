/** morekit_QueryShadow_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestQueryShadowUnmarshalAndMap: shadow 字段接收 JSON、mapper 拷入 Dto、审计字段同步到 Dto by:Leftyer dt:2024-08-06 */
func TestQueryShadowUnmarshalAndMap(t *testing.T) {
	raw := []byte(`{"id":"n1","title":"菜单","icon":"HomeOutlined","tag":"moreUser","parentId":"p1","categoryType":4,"categoryStatus":1,"sortOrder":3,"categoryTypeIn":[1,4]}`)
	var q kitrepository.SysCategoryQuery
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	dto := kitmapper.MapperSingle[kitrepository.SysCategoryQuery, kitrepository.SysCategoryDto](q)
	if dto.Title != `菜单` || dto.Icon != `HomeOutlined` || dto.Tag != `moreUser` || dto.ParentId != `p1` ||
		dto.CategoryType != 4 || dto.CategoryStatus != 1 || dto.SortOrder != 3 || dto.Id != `n1` ||
		len(dto.CategoryTypeIn) != 2 {
		t.Fatalf(`shadow 字段未拷入 Dto: %+v`, dto)
	}
}

/** TestQueryShadowUserAndRole: OrgList/IgnoreRoot/User 模糊字段与 RoleQuery 的拷贝 by:Leftyer dt:2024-08-06 */
func TestQueryShadowUserAndRole(t *testing.T) {
	raw := []byte(`{"accountNo":"admin","IgnoreRoot":true,"orgList":[{"orgCode":"o1"}],"accountLike":"a"}`)
	var q kitrepository.SysUserQuery
	if err := json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	u := kitmapper.MapperSingle[kitrepository.SysUserQuery, kitrepository.SysUserDto](q)
	if u.AccountNo != `admin` || !u.IgnoreRoot || len(u.OrgList) != 1 || u.OrgList[0].OrgCode != `o1` ||
		u.AccountLike != `a` {
		t.Fatalf(`SysUserQuery shadow 拷贝失败: %+v`, u.SysUser)
	}

	var r kitrepository.SysRoleQuery
	if err := json.Unmarshal([]byte(`{"roleCode":"admin","IgnoreRoot":true}`), &r); err != nil {
		t.Fatal(err)
	}
	rd := kitmapper.MapperSingle[kitrepository.SysRoleQuery, kitrepository.SysRoleDto](r)
	if rd.RoleCode != `admin` || !rd.IgnoreRoot {
		t.Fatalf(`SysRoleQuery shadow 拷贝失败: %+v`, rd)
	}
}

/** TestQueryShadowLogOperatorInfo: 日志查询不再强制 operatorInfo；传入时指针正确落点 by:Leftyer dt:2024-08-06 */
func TestQueryShadowLogOperatorInfo(t *testing.T) {
	var q kitrepository.SysLogQuery
	if err := json.Unmarshal([]byte(`{"logTitleLike":"登录"}`), &q); err != nil {
		t.Fatal(err)
	}
	if q.OperatorInfo != nil {
		t.Fatalf(`未传 operatorInfo 时应为 nil`)
	}
	dto := kitmapper.MapperSingle[kitrepository.SysLogQuery, kitrepository.SysLogDto](q)
	if dto.LogTitleLike != `登录` {
		t.Fatalf(`logTitleLike 未拷入: %+v`, dto)
	}

	var q2 kitrepository.SysLogQuery
	if err := json.Unmarshal([]byte(`{"operatorInfo":{"accountNo":"op1"}}`), &q2); err != nil {
		t.Fatal(err)
	}
	if q2.OperatorInfo == nil || q2.OperatorInfo.AccountNo != `op1` {
		t.Fatalf(`operatorInfo 指针未落点: %+v`, q2.OperatorInfo)
	}
}

/** TestQueryShadowCurrentUserInfo: 登录上下文访问 shadow 字段（原先走嵌入路径）不受影响 by:Leftyer dt:2024-08-06 */
func TestQueryShadowCurrentUserInfo(t *testing.T) {
	var q kitrepository.SysUserQuery
	payload := []byte(`{"accountNo":"op","accountPwd":"secret","wkNo":"w1","phone":"138"}`)
	if err := json.Unmarshal(payload, &q); err != nil {
		t.Fatal(err)
	}
	if q.AccountNo != `op` || q.AccountPwd != `secret` || q.WkNo != `w1` || q.Phone != `138` {
		t.Fatalf(`service 层直读 shadow 字段失败: %+v`, q.SysUser)
	}
}

/** TestResetTablesRollsBack 种子语句写坏时，前面已执行的 DELETE 必须一起回滚 by:Leftyer dt:2024-08-06 */
func TestResetTablesRollsBack(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openSchemaDB(t)
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO sys_dict (id, ctime, utime, isdeleted, remark, dickey, dicval, dictype, sortorder) VALUES ('keep', '2024-08-06 00:00:00', '2024-08-06 00:00:00', 0, '', 'KEEP', '1', 1, 1)`); err != nil {
		t.Fatalf(`写入字典失败: %v`, err)
	}

	done, err := morekit.DBResetTables(ctx, db, []string{`sys_dict`}, map[string][]string{`sys_dict`: {`INSERT INTO sys_dict (nope) VALUES (1)`}})
	if err == nil {
		t.Fatalf(`坏种子语句应当报错，实际成功: %v`, done)
	}
	if len(done) != 0 {
		t.Fatalf(`失败的批次不应记成已完成: %v`, done)
	}

	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_dict WHERE dickey = 'KEEP'`).Scan(&total); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if total != 1 {
		t.Fatalf(`DELETE 未回滚，原数据丢了: %d 条`, total)
	}
}

/** TestResetTablesRejectsBadName 非法表名在任何写操作前就被拒 by:Leftyer dt:2024-08-06 */
func TestResetTablesRejectsBadName(t *testing.T) {
	db := openSchemaDB(t)
	done, err := morekit.DBResetTables(kitrepository.SystemContext(context.Background()), db, []string{`sys_dict; DROP TABLE sys_user`}, nil)
	if err == nil || !strings.Contains(err.Error(), `无效的表名`) {
		t.Fatalf(`非法表名应被拒绝: done=%v err=%v`, done, err)
	}
	if len(done) != 0 {
		t.Fatalf(`非法表名不应产生已完成项: %v`, done)
	}
}

/** TestResetTablesMultiTableNoFalseDone 两表批次里第二张表种子写坏时，返回的已完成列表必须为空 by:Leftyer dt:2024-08-06 */
func TestResetTablesMultiTableNoFalseDone(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	db := openSchemaDB(t)
	if err := morekit.DBInitSysSchema(ctx, db); err != nil {
		t.Fatalf(`建表失败: %v`, err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO sys_role (id, ctime, utime, isdeleted, rolecode, rolename, sortorder) VALUES ('r1', '2024-08-06 00:00:00', '2024-08-06 00:00:00', 0, 'root', '超管', 1)`); err != nil {
		t.Fatalf(`写入角色失败: %v`, err)
	}

	done, err := morekit.DBResetTables(ctx, db, []string{`sys_dict`, `sys_role`}, map[string][]string{`sys_role`: {`INSERT INTO sys_role (nope) VALUES (1)`}})
	if err == nil {
		t.Fatalf(`坏种子语句应当报错，实际成功: %v`, done)
	}
	if len(done) != 0 {
		t.Fatalf(`整批回滚后不应报告任何已完成表: %v`, done)
	}

	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM sys_role WHERE id = 'r1'`).Scan(&total); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if total != 1 {
		t.Fatalf(`回滚后角色数据应保留，实际 %d 条`, total)
	}
}

/** TestRepositorySetLoggerNil 宿主传 nil 时保留默认日志函数，错误路径不能空指针 by:Leftyer dt:2024-08-06 */
func TestRepositorySetLoggerNil(t *testing.T) {
	db := newKitRepoSysDB(t)
	repo := kitrepository.BaseRepo[kitrepository.SysUser](db, `no_such_table`, func(dto kitrepository.SysUserDto, sb *strings.Builder) ([]any, error) { return nil, nil })
	morekit.RepositorySetLogger(nil)
	defer morekit.RepositorySetLogger(func(format string, args ...any) {})
	if _, err := repo.GetSingle(kitrepository.SystemContext(context.Background()), kitrepository.SysUserDto{}); err == nil {
		t.Fatal(`查不存在的表应报错`)
	}
}

/** TestDBUpVersionRejectsEmpty 空版本写库会把库里 CurrtVersion 冲成空串，必须直接拒绝 by:Leftyer dt:2024-08-06 */
func TestDBUpVersionRejectsEmpty(t *testing.T) {
	db := openSchemaDB(t)
	if err := morekit.DBUpVersion(kitrepository.SystemContext(context.Background()), db, ``); err == nil {
		t.Fatal(`空版本应报错`)
	}
	if err := morekit.DBUpVersion(kitrepository.SystemContext(context.Background()), db, `0.4.35`); err != nil {
		t.Fatalf(`写版本失败: %v`, err)
	}
}

/** TestBootstrapValidatesRequiredFields 缺库名或缓存目录名时直接报错，不落盘 by:Leftyer dt:2024-08-06 */
func TestBootstrapValidatesRequiredFields(t *testing.T) {
	if _, err := morekit.Bootstrap(morekit.BootstrapConfig{}); err == nil ||
		!strings.Contains(err.Error(), `数据库名不能为空`) {
		t.Fatalf(`缺库名应报错: %v`, err)
	}
	if _, err := morekit.Bootstrap(morekit.BootstrapConfig{DBName: `kit_boot`}); err == nil ||
		!strings.Contains(err.Error(), `缓存目录名不能为空`) {
		t.Fatalf(`缺缓存目录名应报错: %v`, err)
	}
}
