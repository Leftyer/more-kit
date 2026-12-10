/** morekit_CategoryData_test.go 动态分类数据：分页上限、编辑未命中、批量删除去重 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** kitSeedDynTable 建一张动态表并写入 n 行，返回表名 by:Leftyer dt:2024-08-06 */
func kitSeedDynTable(t *testing.T, ctx context.Context, tag string, n int) {
	t.Helper()
	morekit.SetCategoryColumnMap(map[string][]kitrepository.ColumnMeta{tag: {{Key: `name`, Title: `名称`, Type: `string`}}})
	for range n {
		if res := kitrepository.AddCategoryData(ctx, tag, map[string]any{`name`: `行`}, ``); res.Code != 1 {
			t.Fatalf(`造动态表数据失败: %s`, res.Message)
		}
	}
}

/** TestGetCategoryDataPageSizeCapped 宿主传超大 pageSize 时按 500 封顶，不把整表拉进内存 by:Leftyer dt:2024-08-06 */
func TestGetCategoryDataPageSizeCapped(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_page`, 505)
	res := kitrepository.GetCategoryDataList(ctx, `t_dyn_page`, 1, 100000, ``, ``)
	if res.Code != 1 {
		t.Fatalf(`分页查询失败: %s`, res.Message)
	}
	data, ok := res.Data.(map[string]any)
	if !ok {
		t.Fatalf(`返回结构异常: %T`, res.Data)
	}
	list, ok := data[`list`].([]map[string]any)
	if !ok {
		t.Fatalf(`列表结构异常: %T`, data[`list`])
	}
	if len(list) != 500 {
		t.Fatalf(`每页应封顶 500 条，实际 %d 条`, len(list))
	}
}

/** TestEditCategoryDataMissingRow 编辑不存在的记录必须报错，不能返回假成功 by:Leftyer dt:2024-08-06 */
func TestEditCategoryDataMissingRow(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_edit`, 1)
	res := kitrepository.EditCategoryData(ctx, `t_dyn_edit`, `no-such-id`, map[string]any{`name`: `改`}, ``)
	if res.Code == 1 {
		t.Fatal(`编辑不存在的记录应返回失败`)
	}
	if !strings.Contains(res.Message, `不存在`) {
		t.Fatalf(`错误文案应点明记录不存在，实际 %s`, res.Message)
	}
}

/** TestEditCategoryDataRejectsDeletedRow 已软删的行不能再被编辑 by:Leftyer dt:2024-08-06 */
func TestEditCategoryDataRejectsDeletedRow(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_del`, 1)
	id := kitDynFirstID(t, ctx, `t_dyn_del`)
	if res := kitrepository.RemoveCategoryData(ctx, `t_dyn_del`, []string{id}, ``); res.Code != 1 {
		t.Fatalf(`软删除失败: %s`, res.Message)
	}
	if res := kitrepository.EditCategoryData(ctx, `t_dyn_del`, id, map[string]any{`name`: `改`}, ``); res.Code == 1 {
		t.Fatal(`已删除的记录不应允许编辑`)
	}
}

/** TestRemoveCategoryDataDedupIDs 多选里带重复 id 时按去重后的行数比可见行数，不能整体报错 by:Leftyer dt:2024-08-06 */
func TestRemoveCategoryDataDedupIDs(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_dup`, 1)
	id := kitDynFirstID(t, ctx, `t_dyn_dup`)
	if res := kitrepository.RemoveCategoryData(ctx, `t_dyn_dup`, []string{id, id}, ``); res.Code != 1 {
		t.Fatalf(`重复 id 应去重后删除成功，实际 %s`, res.Message)
	}
	var left int64
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT COUNT(*) FROM t_dyn_dup WHERE isdeleted = 0`).Scan(&left); err != nil {
		t.Fatalf(`统计失败: %v`, err)
	}
	if left != 0 {
		t.Fatalf(`删除后不应残留可见行，实际 %d 行`, left)
	}
}

/** kitDynFirstID 取动态表首行 id by:Leftyer dt:2024-08-06 */
func kitDynFirstID(t *testing.T, ctx context.Context, tag string) string {
	t.Helper()
	var id string
	if err := kitrepository.DBManager.QueryRow(ctx, `SELECT id FROM `+tag+` WHERE isdeleted = 0 LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf(`取动态表首行失败: %v`, err)
	}
	return id
}
