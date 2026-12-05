/* mapper_plan_test.go 包内验证：字段直搬只在标量同型时启用，结果与 copier 逐字段一致 by:Leftyer dt:2024-08-06 */

package kitmapper

import (
	"reflect"
	"testing"

	"github.com/jinzhu/copier"
)

/* PlanInner 内嵌结构，验证字段名穿透内嵌层 */
type PlanInner struct {
	Id    string
	CTime string
}

/* planScalar 全标量：应命中直搬 */
type planScalar struct {
	PlanInner
	Title    string
	Amount   int64
	Ratio    float64
	Enabled  bool
	Hidden   uint8
	Repeated int
}

/* planScalarDto 字段顺序打乱、命名一致，仍应命中 */
type planScalarDto struct {
	Repeated int
	Amount   int64
	PlanInner
	Enabled bool
	Title   string
	Ratio   float64
	Hidden  uint8
}

/* planSliced 含切片：必须让位给 copier 深拷贝 */
type planSliced struct {
	Title string
	IdIn  []string
}

/* planSlicedDto 与源同构 */
type planSlicedDto struct {
	IdIn  []string
	Title string
}

/* planTyped 同名但类型不同：必须让位给 copier */
type planTyped struct {
	Title string
	Count string
}

/* planTypedDto 与源同名不同型 */
type planTypedDto struct {
	Title string
	Count int
}

/* planExtra 源端没有目标独有字段的对照 */
type planExtra struct {
	Title string
}

/* planExtraDto 多出查询槽位 */
type planExtraDto struct {
	Title     string
	QuerySlot string
}

/* planPtr 含指针字段：copier 会另开内存，直搬语义不同，必须回落 */
type planPtr struct {
	Title string
	Limit *int
}

/* planPtrDto 与源同构 */
type planPtrDto struct {
	Limit *int
	Title string
}

/* TestPlanEnabledOnlyForPlain 标量与切片/映射命中；同名不同型、含指针一律回落 by:Leftyer dt:2024-08-06 */
func TestPlanEnabledOnlyForPlain(t *testing.T) {
	if _, ok := mapperPlanFor(reflect.TypeFor[planScalar](), reflect.TypeFor[planScalarDto]()); !ok {
		t.Fatalf("全标量类型对应当命中直搬")
	}
	if _, ok := mapperPlanFor(reflect.TypeFor[planSliced](), reflect.TypeFor[planSlicedDto]()); !ok {
		t.Fatalf("切片字段（copier 同样共享底层）应当命中")
	}
	if _, ok := mapperPlanFor(reflect.TypeFor[planTyped](), reflect.TypeFor[planTypedDto]()); ok {
		t.Fatalf("同名不同型必须回落 copier，避免漏掉其转换或报错路径")
	}
	if _, ok := mapperPlanFor(reflect.TypeFor[planPtr](), reflect.TypeFor[planPtrDto]()); ok {
		t.Fatalf("指针字段必须回落 copier，它会给目标另开内存")
	}
	/* 目标独有字段只留零值，不影响命中 */
	if _, ok := mapperPlanFor(reflect.TypeFor[planExtra](), reflect.TypeFor[planExtraDto]()); !ok {
		t.Fatalf("目标独有字段不该导致回落")
	}
	if got := MapperSingle[planExtra, planExtraDto](planExtra{Title: "甲"}); got.Title != "甲" || got.QuerySlot != "" {
		t.Fatalf("目标独有字段应为零值: %+v", got)
	}
}

/* TestPlanMatchesCopier 直搬结果必须与 copier 逐字段相同，内嵌字段一并覆盖 by:Leftyer dt:2024-08-06 */
func TestPlanMatchesCopier(t *testing.T) {
	src := planScalar{PlanInner: PlanInner{Id: "3f1b2c4d-0000-4000-8000-000000000001", CTime: "2024-08-06 10:00:00"},
		Title:    "登录成功",
		Amount:   1200,
		Ratio:    0.75,
		Enabled:  true,
		Hidden:   9,
		Repeated: 3,
	}

	got := MapperSingle[planScalar, planScalarDto](src)
	var want planScalarDto
	if err := copier.Copy(&want, src); err != nil {
		t.Fatalf("copier 基线失败: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("直搬结果与 copier 不一致:\n got=%+v\nwant=%+v", got, want)
	}
}

/* TestBatchMatchesSingle 批量结果必须与逐条转换一致，且保持输入顺序 by:Leftyer dt:2024-08-06 */
func TestBatchMatchesSingle(t *testing.T) {
	src := make([]planScalar, 5)
	for i := range src {
		src[i].Title, src[i].Repeated = "标题", i
	}
	batch := MapperBatch[planScalar, planScalarDto](src)
	if len(batch) != len(src) {
		t.Fatalf("长度不一致: %d vs %d", len(batch), len(src))
	}
	for i := range src {
		if batch[i] != MapperSingle[planScalar, planScalarDto](src[i]) {
			t.Fatalf("第 %d 条与单条转换不一致: %+v", i, batch[i])
		}
		if batch[i].Repeated != i {
			t.Fatalf("顺序被打乱: 第 %d 条拿到 %d", i, batch[i].Repeated)
		}
	}
}

/* TestBatchPtrFallsBack 含指针类型走 copier，每个元素的目标指针必须是新内存 by:Leftyer dt:2024-08-06 */
func TestBatchPtrFallsBack(t *testing.T) {
	limit := 10
	src := []planPtr{{Title: "甲", Limit: &limit}}
	dst := MapperBatch[planPtr, planPtrDto](src)
	if dst[0].Title != "甲" || dst[0].Limit == nil || *dst[0].Limit != 10 {
		t.Fatalf("回落路径结果错误: %+v", dst[0])
	}
	*dst[0].Limit = 99
	if limit != 10 {
		t.Fatalf("回落路径应给目标另开内存，源被连带修改")
	}
}

/* BenchmarkMapperBatchScalar 全标量类型对的批量开销 by:Leftyer dt:2024-08-06 */
func BenchmarkMapperBatchScalar(b *testing.B) {
	src := make([]planScalar, 200)
	for i := range src {
		src[i].Title, src[i].Amount, src[i].Repeated = "登录成功", int64(i), i
	}
	b.ResetTimer()
	for b.Loop() {
		_ = MapperBatch[planScalar, planScalarDto](src)
	}
}
