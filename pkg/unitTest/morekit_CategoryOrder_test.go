/** morekit_CategoryOrder_test.go 动态表分页稳定排序与保留列大小写兼容的用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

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
