/** morekit_CategoryEdit_test.go 动态表编辑的保留列与入参隔离用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"context"
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitrepository"
	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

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
