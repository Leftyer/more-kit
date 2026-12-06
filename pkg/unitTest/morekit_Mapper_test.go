/** morekit_Mapper_test.go 反射结构体映射用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

type TestSource struct {
	Id   string
	Name string
	Age  int
}
type TestTarget struct {
	Id   string
	Name string
	Age  int
}

/** TestUnit-MapperSingle by:Leftyer dt:2024-08-06 */
func TestMapperSingle(t *testing.T) {
	fmt.Println(`========== MapperSingle Begin ==========`)
	src := TestSource{Id: `t_001`, Name: `test`, Age: 22}
	dst := morekit.MapperSingle[TestSource, TestTarget](src)
	if dst.Id != src.Id || dst.Name != src.Name || dst.Age != src.Age {
		t.Fatal(`MapperSingle 字段复制不匹配`)
	}
	fmt.Println(`MapperSingle Result:=>` + fmt.Sprintf(`%+v`, dst))
	fmt.Println(`========== MapperSingle End ==========`)
}

/** TestBenchmark-MapperSingle by:Leftyer dt:2024-08-06 */
func BenchmarkMapperSingle(b *testing.B) {
	fmt.Println(`========== BenchmarkMapperSingle Begin ==========`)
	src := TestSource{Id: `t_001`, Name: repoBenchTable, Age: 99}
	for b.Loop() {
		_ = morekit.MapperSingle[TestSource, TestTarget](src)
	}
	fmt.Println(`========== BenchmarkMapperSingle End ==========`)
}

/** TestUnit-MapperBatch by:Leftyer dt:2024-08-06 */
func TestMapperBatch(t *testing.T) {
	fmt.Println(`========== MapperBatch Begin ==========`)
	srcList := []TestSource{
		{Id: `b_001`, Name: `batch1`, Age: 10},
		{Id: `b_002`, Name: `batch2`, Age: 20},
	}
	dstList := morekit.MapperBatch[TestSource, TestTarget](srcList)
	if len(dstList) != len(srcList) {
		t.Fatal(`MapperBatch 数组长度不一致`)
	}
	fmt.Println(`MapperBatch Result:=>` + fmt.Sprintf(`%+v`, dstList))
	fmt.Println(`========== MapperBatch End ==========`)
}

/** TestBenchmark-MapperBatch by:Leftyer dt:2024-08-06 */
func BenchmarkMapperBatch(b *testing.B) {
	fmt.Println(`========== BenchmarkMapperBatch Begin ==========`)
	srcList := []TestSource{
		{Id: `b_001`, Name: `bench1`, Age: 10},
		{Id: `b_002`, Name: `bench2`, Age: 20},
		{Id: `b_003`, Name: `bench3`, Age: 30},
	}
	for b.Loop() {
		_ = morekit.MapperBatch[TestSource, TestTarget](srcList)
	}
	fmt.Println(`========== BenchmarkMapperBatch End ==========`)
}
