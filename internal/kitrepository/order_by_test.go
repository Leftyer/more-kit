/* order_by_test.go ORDER BY 解析单测 by:Leftyer dt:2024-08-06 */

package kitrepository

import "testing"

/* orderCase 仅保留排序相关的两个投影字段，供反射读取 */
type orderCase struct {
	SortField string
	SortType  string
}

/* getOrderBySql 需支持逗号分隔多列、容忍空格，并拒绝任何非标识符片段 by:Leftyer dt:2024-08-06 */
func TestGetOrderBySql(t *testing.T) {
	cases := []struct {
		dto  orderCase
		want string
	}{
		{orderCase{}, ` ORDER BY ctime DESC `},
		{orderCase{SortField: "sortorder", SortType: "asc"}, ` ORDER BY sortorder ASC `},
		{orderCase{SortField: "grouptype,sortorder", SortType: "asc"}, ` ORDER BY grouptype ASC, sortorder ASC `},
		{orderCase{SortField: "resourcetype, ctime"}, ` ORDER BY resourcetype DESC, ctime DESC `},
		{orderCase{SortField: " grouptype "}, ` ORDER BY grouptype DESC `},
		{orderCase{SortField: "id;drop table sys_user"}, ` ORDER BY ctime DESC `},
		{orderCase{SortField: "grouptype,1=1"}, ` ORDER BY ctime DESC `},
		{orderCase{SortField: "grouptype,"}, ` ORDER BY ctime DESC `},
	}
	for _, c := range cases {
		if got := getOrderBySql(c.dto); got != c.want {
			t.Fatalf("getOrderBySql(%+v) = %q, want %q", c.dto, got, c.want)
		}
	}
}
