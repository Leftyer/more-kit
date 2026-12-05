/* kitmapper_parity_test.go 映射器 nil 元素、直搬一致性与批量顺序 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"reflect"
	"testing"

	"github.com/jinzhu/copier"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* mapperNilSrc / mapperNilDst 全标量同型字段，命中直搬快路径 by:Leftyer dt:2024-08-06 */
type mapperNilSrc struct {
	Id   int64
	Name string
}

/* mapperNilDst 与源同型同名 by:Leftyer dt:2024-08-06 */
type mapperNilDst struct {
	Id   int64
	Name string
}

/* MapperInner 内嵌结构，验证字段名穿透内嵌层 by:Leftyer dt:2024-08-06 */
type MapperInner struct {
	Id    string
	CTime string
}

/* mapperScalar 全标量：命中直搬 by:Leftyer dt:2024-08-06 */
type mapperScalar struct {
	MapperInner
	Title    string
	Amount   int64
	Ratio    float64
	Enabled  bool
	Hidden   uint8
	Repeated int
}

/* mapperScalarDto 字段顺序打乱、命名一致，仍应命中 by:Leftyer dt:2024-08-06 */
type mapperScalarDto struct {
	Repeated int
	Amount   int64
	MapperInner
	Enabled bool
	Title   string
	Ratio   float64
	Hidden  uint8
}

/* mapperPtr 含指针字段：copier 会另开内存，必须回落 by:Leftyer dt:2024-08-06 */
type mapperPtr struct {
	Title string
	Limit *int
}

/* mapperPtrDto 与源同构 by:Leftyer dt:2024-08-06 */
type mapperPtrDto struct {
	Limit *int
	Title string
}

/* TestKitMapperBatchNilElement 整批遇 nil 指针元素不得 panic，该位置保持零值 by:Leftyer dt:2024-08-06 */
func TestKitMapperBatchNilElement(t *testing.T) {
	dst := morekit.MapperBatch[*mapperNilSrc, mapperNilDst]([]*mapperNilSrc{{Id: 1, Name: "a"}, nil, {Id: 3, Name: "c"}})
	if len(dst) != 3 || dst[0].Id != 1 || dst[0].Name != "a" || dst[1].Id != 0 || dst[1].Name != "" || dst[2].Id != 3 {
		t.Fatalf("批量 nil 元素处理不符: %+v", dst)
	}
}

/* TestKitMapperSingleNilPointer 单条路径 nil 指针同样返回零值 by:Leftyer dt:2024-08-06 */
func TestKitMapperSingleNilPointer(t *testing.T) {
	if dst := morekit.MapperSingle[*mapperNilSrc, mapperNilDst](nil); dst.Id != 0 || dst.Name != "" {
		t.Fatalf("nil 入参应返回零值，实际 %+v", dst)
	}
}

/* TestKitMapperMatchesCopier 直搬结果必须与 copier 逐字段相同，内嵌字段一并覆盖 by:Leftyer dt:2024-08-06 */
func TestKitMapperMatchesCopier(t *testing.T) {
	src := mapperScalar{MapperInner: MapperInner{Id: "3f1b2c4d-0000-4000-8000-000000000001", CTime: "2024-08-06 10:00:00"},
		Title: "登录成功", Amount: 1200, Ratio: 0.75, Enabled: true, Hidden: 9, Repeated: 3}
	got := morekit.MapperSingle[mapperScalar, mapperScalarDto](src)
	var want mapperScalarDto
	if err := copier.Copy(&want, src); err != nil {
		t.Fatalf("copier 基线失败: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("直搬结果与 copier 不一致:\n got=%+v\nwant=%+v", got, want)
	}
}

/* TestKitMapperBatchMatchesSingle 批量结果必须与逐条转换一致，且保持输入顺序 by:Leftyer dt:2024-08-06 */
func TestKitMapperBatchMatchesSingle(t *testing.T) {
	src := make([]mapperScalar, 5)
	for i := range src {
		src[i].Title, src[i].Repeated = "标题", i
	}
	for i, item := range morekit.MapperBatch[mapperScalar, mapperScalarDto](src) {
		if item != morekit.MapperSingle[mapperScalar, mapperScalarDto](src[i]) || item.Repeated != i {
			t.Fatalf("第 %d 条与单条转换不一致或顺序被打乱: %+v", i, item)
		}
	}
}

/* TestKitMapperBatchPtrFallsBack 含指针类型每个元素的目标指针必须是新内存 by:Leftyer dt:2024-08-06 */
func TestKitMapperBatchPtrFallsBack(t *testing.T) {
	limit := 10
	dst := morekit.MapperBatch[mapperPtr, mapperPtrDto]([]mapperPtr{{Title: "甲", Limit: &limit}})
	if dst[0].Title != "甲" || dst[0].Limit == nil || *dst[0].Limit != 10 {
		t.Fatalf("回落路径结果错误: %+v", dst[0])
	}
	*dst[0].Limit = 99
	if limit != 10 {
		t.Fatal("回落路径应给目标另开内存，源被连带修改")
	}
}

/* BenchmarkKitMapperBatchScalar 全标量类型对的批量开销 by:Leftyer dt:2024-08-06 */
func BenchmarkKitMapperBatchScalar(b *testing.B) {
	src := make([]mapperScalar, 200)
	for i := range src {
		src[i].Title, src[i].Amount, src[i].Repeated = "登录成功", int64(i), i
	}
	b.ResetTimer()
	for b.Loop() {
		_ = morekit.MapperBatch[mapperScalar, mapperScalarDto](src)
	}
}
