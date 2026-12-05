/* repository_robust_test.go 动态表关键字过滤与三向补齐的失败容忍 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitdb"
	"gitee.com/Leftyer/more-kit/internal/kitschema"
)

/* useTempDB 建一个临时 SQLite 库并注入为全局句柄，测试结束还原 by:Leftyer dt:2024-08-06 */
func useTempDB(t *testing.T, name string, ddl ...string) kitdb.DBer {
	t.Helper()
	db, err := kitdb.DBCore(kitdb.DBConfig{DBType: kitdb.DBTypeSQLite, ConnStr: t.TempDir(), DBName: name})
	if err != nil {
		t.Fatalf("打开 SQLite 失败: %v", err)
	}
	previous := DBManager
	SetDBManager(db)
	t.Cleanup(func() {
		SetDBManager(previous)
		_ = db.Close()
	})
	for _, stmt := range ddl {
		if err := kitdb.ExecSQL(context.Background(), db, "test", stmt); err != nil {
			t.Fatalf("建表失败: %v", err)
		}
	}
	return db
}

/* TestGetCategoryDataListRejectsIllegalKeywordColumn 列定义里的非法列名不能拼进 SQL，更不能变成恒真条件 by:Leftyer dt:2024-08-06 */
func TestGetCategoryDataListRejectsIllegalKeywordColumn(t *testing.T) {
	db := useTempDB(t, "catrobust",
		`CREATE TABLE cat_a (id TEXT PRIMARY KEY, ctime TEXT, utime TEXT, isdeleted INTEGER DEFAULT 0,
			remark TEXT, workspace TEXT, name TEXT);`)
	ctx := context.Background()
	if _, err := db.Exec(ctx, `INSERT INTO cat_a (id, ctime, utime, isdeleted, workspace, name)
		VALUES ($1, $2, $3, 0, '', 'abc')`, "r1", "2024-08-06 10:00:00", "2024-08-06 10:00:00"); err != nil {
		t.Fatalf("插入测试数据失败: %v", err)
	}

	previous := CategoryColumns("cat_a")
	SetCategoryColumns(map[string][]ColumnMeta{
		"cat_a": {{Key: "name", Type: colTypeString}, {Key: "name) OR 1=1 --", Type: colTypeString}},
	})
	t.Cleanup(func() { SetCategoryColumns(map[string][]ColumnMeta{"cat_a": previous}) })

	hit := GetCategoryDataList(ctx, "cat_a", 1, 10, "abc", "")
	if hit.Code != 1 {
		t.Fatalf("关键字检索失败: %s", hit.Message)
	}
	miss := GetCategoryDataList(ctx, "cat_a", 1, 10, "不存在的关键字", "")
	if miss.Code != 1 {
		t.Fatalf("未命中检索失败: %s", miss.Message)
	}
	total, _ := miss.Data.(map[string]any)["total"].(int64)
	if total != 0 {
		t.Fatalf("非法列名被拼进 SQL，未命中却返回 %d 行", total)
	}
}

/* TestSysUserOrgRoleEnrichKeepsPartial 组织/角色表缺失时，用户信息仍要补上，不能整体放弃 by:Leftyer dt:2024-08-06 */
func TestSysUserOrgRoleEnrichKeepsPartial(t *testing.T) {
	useTempDB(t, "enrichrobust", kitschema.SQLForTable("sys_user")...)
	ctx := context.Background()
	if _, err := DBManager.Exec(ctx, `INSERT INTO sys_user
		(id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno)
		VALUES ($1, $2, $3, 0, '', $4, $5, $6, '', 1, 3, '')`,
		"u1", "2024-08-06 10:00:00", "2024-08-06 10:00:00", "leftyer", "13800000000", "hash"); err != nil {
		t.Fatalf("插入用户失败: %v", err)
	}

	list := []*SysUserOrgRoleDto{{UserId: "u1", OrgId: "o1", RoleId: "ro1"}}
	SysUserOrgRoleEnrichInfo(ctx, list)
	if list[0].UserInfo.AccountNo != "leftyer" {
		t.Fatalf("组织/角色查询失败不应连累用户信息，实际 %+v", list[0].UserInfo)
	}
}

/* TestScanNullStringColumn 可空 TEXT 列为 NULL 时不能打断整表扫描，按空串处理 by:Leftyer dt:2024-08-06 */
func TestScanNullStringColumn(t *testing.T) {
	useTempDB(t, "nullscan", kitschema.SQLForTable("sys_user")...)
	ctx := context.Background()
	if _, err := DBManager.Exec(ctx, `INSERT INTO sys_user
		(id, ctime, utime, isdeleted, remark, accountno, phone, accountpwd, avatar, isactive, accounttype, wkno)
		VALUES ($1, $2, $3, 0, NULL, $4, $5, $6, NULL, 1, 3, NULL)`,
		"u2", "2024-08-06 10:00:00", "2024-08-06 10:00:00", "nulluser", "13900000000", "hash"); err != nil {
		t.Fatalf("插入用户失败: %v", err)
	}
	users, err := SysUserRepo(DBManager).GetList(ctx, SysUserDto{})
	if err != nil {
		t.Fatalf("NULL 列不应让列表查询失败: %v", err)
	}
	if len(users) != 1 || users[0].Remark != "" || users[0].Avatar != "" || users[0].WkNo != "" {
		t.Fatalf("NULL 列应落为空串，实际 %+v", users)
	}
}
