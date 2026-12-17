/** morekit_CategoryData_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeftyerPro/more-kit/internal/kitrepository"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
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

/** kitDynRow 取动态表首行的完整映射，供整行回传场景使用 by:Leftyer dt:2024-08-06 */
func kitDynRow(t *testing.T, ctx context.Context, tag string) map[string]any {
	t.Helper()
	res := kitrepository.GetCategoryDataList(ctx, tag, 1, 10, ``, ``)
	if res.Code != 1 {
		t.Fatalf(`列表查询失败: %s`, res.Message)
	}
	payload, ok := res.Data.(map[string]any)
	if !ok {
		t.Fatalf(`列表返回结构异常: %T`, res.Data)
	}
	list, ok := payload[`list`].([]map[string]any)
	if !ok || len(list) == 0 {
		t.Fatalf(`列表为空: %v`, payload)
	}
	return list[0]
}

/** TestEditCategoryDataIgnoresReservedColumns 宿主整行回传时 id/ctime/isdeleted 不能进 SET 子句 by:Leftyer dt:2024-08-06 */
func TestEditCategoryDataIgnoresReservedColumns(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	kitSeedDynTable(t, ctx, `t_dyn_reserved`, 1)
	row := kitDynRow(t, ctx, `t_dyn_reserved`)
	originId, originCTime := fmt.Sprint(row[`id`]), fmt.Sprint(row[`ctime`])

	row[`name`] = `改后`
	row[`id`] = `hacked-id`
	row[`ctime`] = `2024-08-06 00:00:00`
	row[`isdeleted`] = int64(1)
	if res := kitrepository.EditCategoryData(ctx, `t_dyn_reserved`, originId, row, ``); res.Code != 1 {
		t.Fatalf(`编辑失败: %s`, res.Message)
	}

	back := kitDynRow(t, ctx, `t_dyn_reserved`)
	if fmt.Sprint(back[`name`]) != `改后` {
		t.Fatalf(`业务字段未更新: %v`, back[`name`])
	}
	if fmt.Sprint(back[`id`]) != originId {
		t.Fatalf(`id 被整行回传改写: %v`, back[`id`])
	}
	if fmt.Sprint(back[`ctime`]) != originCTime {
		t.Fatalf(`ctime 被整行回传改写: %v`, back[`ctime`])
	}
}

/** TestAddCategoryDataKeepsCallerMap 新增不能往调用方的 map 里塞 id/ctime 等审计列 by:Leftyer dt:2024-08-06 */
func TestAddCategoryDataKeepsCallerMap(t *testing.T) {
	withServiceDB(t)
	ctx := kitrepository.SystemContext(context.Background())
	morekit.SetCategoryColumnMap(map[string][]kitrepository.ColumnMeta{`t_dyn_keep`: {{Key: `name`, Title: `名称`, Type: `string`}}})
	input := map[string]any{`name`: `原始`}
	if res := kitrepository.AddCategoryData(ctx, `t_dyn_keep`, input, ``); res.Code != 1 {
		t.Fatalf(`新增失败: %s`, res.Message)
	}
	if len(input) != 1 || input[`name`] != `原始` {
		t.Fatalf(`调用方 map 被改写: %v`, input)
	}
}

/** TestCategoryPageOrderStable 同一秒写入的多行，翻页结果必须稳定且不重复 by:Leftyer dt:2024-08-06 */
func TestCategoryPageOrderStable(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	kitSeedDynTable(t, ctx, `t_order`, 5)
	svc := morekit.ManGlobalService()
	seen := map[string]bool{}
	for page := 1; page <= 5; page++ {
		res := svc.GetList(ctx, `t_order`, page, 1, ``, ``)
		if res.Code != 1 {
			t.Fatalf(`第 %d 页查询失败: %v`, page, res.Message)
		}
		list, ok := res.Data.(map[string]any)[`list`].([]map[string]any)
		if !ok || len(list) != 1 {
			t.Fatalf(`第 %d 页应有 1 行，实际 %v`, page, res.Data)
		}
		id, _ := list[0][`id`].(string)
		if id == `` {
			t.Fatalf(`第 %d 页返回行缺少 id: %v`, page, list[0])
		}
		if seen[id] {
			t.Fatalf(`翻页出现重复行 id=%s（排序不稳定）`, id)
		}
		seen[id] = true
	}
	if len(seen) != 5 {
		t.Fatalf(`五页应覆盖 5 行，实际 %d`, len(seen))
	}
}

/** TestCategoryAddCaseInsensitiveReserved 宿主回传 "ID"/"Workspace" 这类大小写变体不能建表失败，也不能覆盖仓储生成的值 by:Leftyer dt:2024-08-06 */
func TestCategoryAddCaseInsensitiveReserved(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	morekit.SetCategoryColumnMap(map[string][]morekit.ColumnMeta{`t_case`: {{Key: `name`, Title: `名称`, Type: `string`}}})
	res := morekit.ManGlobalService().Add(ctx, `t_case`, map[string]any{`ID`: `host-id`, `Workspace`: `host-ws`, `name`: `甲`}, `real-ws`)
	if res.Code != 1 {
		t.Fatalf(`新增应成功，实际 %v`, res.Message)
	}
	list := morekit.ManGlobalService().GetList(ctx, `t_case`, 1, 10, ``, `real-ws`)
	if list.Code != 1 {
		t.Fatalf(`查询失败: %v`, list.Message)
	}
	rows := list.Data.(map[string]any)[`list`].([]map[string]any)
	if len(rows) != 1 {
		t.Fatalf(`工区 real-ws 下应有 1 行，实际 %d`, len(rows))
	}
	if rows[0][`id`] == `host-id` {
		t.Fatalf(`宿主传入的 ID 不得覆盖仓储生成的 id`)
	}
	if rows[0][`name`] != `甲` {
		t.Fatalf(`业务字段丢失: %v`, rows[0])
	}
}

/** TestCategoryImportRoundTripExport 导出的 JSON 带着 workspace/id 再导入不能报“字段不匹配” by:Leftyer dt:2024-08-06 */
func TestCategoryImportRoundTripExport(t *testing.T) {
	ctx := kitrepository.SystemContext(context.Background())
	withServiceDB(t)
	morekit.SetCategoryColumnMap(map[string][]morekit.ColumnMeta{`t_round`: {{Key: `name`, Title: `名称`, Type: `string`}}})
	raw := `[{"id":"a1","ctime":"2024-08-06 10:00:00","utime":"2024-08-06 10:00:00","isdeleted":0,"workspace":"w1","name":"甲"}]`
	path := filepath.Join(t.TempDir(), `round.json`)
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatalf(`写导入文件失败: %v`, err)
	}
	res := morekit.ManGlobalService().Import(ctx, `t_round`, path, `w1`)
	if res.Code != 1 {
		t.Fatalf(`导入应成功，实际 %v`, res.Message)
	}
	list := morekit.ManGlobalService().GetList(ctx, `t_round`, 1, 10, ``, `w1`)
	rows := list.Data.(map[string]any)[`list`].([]map[string]any)
	if len(rows) != 1 || rows[0][`name`] != `甲` {
		t.Fatalf(`导入结果不对: %v`, rows)
	}
}
