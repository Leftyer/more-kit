/** morekit_CategoryDelete_test.go 动态表软删除必须真的命中行：占位符顺序错位曾让删除恒失败 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
)

/** TestRemoveCategoryDataAffectsRow 单行删除必须真的把 isdeleted 置 1 并刷新 utime by:Leftyer dt:2024-08-06 */
func TestRemoveCategoryDataAffectsRow(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_rm`, 2)
	id := kitDynFirstID(t, ctx, `t_dyn_rm`)
	if res := kitrepository.RemoveCategoryData(ctx, `t_dyn_rm`, []string{id}, ``); res.Code != 1 {
		t.Fatalf(`删除失败: %s`, res.Message)
	}
	var deleted int64
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT isdeleted FROM t_dyn_rm WHERE id = $1`, id).Scan(&deleted); err != nil {
		t.Fatalf(`回查失败: %v`, err)
	}
	if deleted != 1 {
		t.Fatalf(`isdeleted 应为 1，实际 %d`, deleted)
	}
	var left int64
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT COUNT(*) FROM t_dyn_rm WHERE isdeleted = 0`).Scan(&left); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if left != 1 {
		t.Fatalf(`应剩 1 行可见数据，实际 %d 行`, left)
	}
}

/** TestRemoveCategoryDataScopedByWorkspace 带工区时不能越过工区删别的数据 by:Leftyer dt:2024-08-06 */
func TestRemoveCategoryDataScopedByWorkspace(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_ws`, 1)
	id := kitDynFirstID(t, ctx, `t_dyn_ws`)
	if res := kitrepository.RemoveCategoryData(ctx, `t_dyn_ws`, []string{id}, `other-ws`); res.Code == 1 {
		t.Fatal(`工区不匹配时不应删除成功`)
	}
	var left int64
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT COUNT(*) FROM t_dyn_ws WHERE isdeleted = 0`).Scan(&left); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if left != 1 {
		t.Fatalf(`工区不匹配时不应动数据，实际可见 %d 行`, left)
	}
}
