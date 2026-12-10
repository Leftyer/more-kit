/** morekit_ResetTables_test.go 重置表事务化与启动装配校验用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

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
