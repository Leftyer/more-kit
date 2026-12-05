/* field_cache_test.go 包内验证：db 标签字段索引缓存与逐行解析的行为一致 by:Leftyer dt:2024-08-06 */

package kitrepository

import (
	"reflect"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitutility"
)

/* cacheProbe 覆盖三种标签形态：内嵌结构体、带选项的标签、显式忽略 */
type cacheProbe struct {
	kitutility.BaseEntity
	Title  string `json:"title" db:"title"`
	Amount int64  `json:"amount" db:"amount,omitempty"`
	Hidden string `json:"-"`
	Legacy string `json:"legacy" db:"-"`
}

/* walkUncached 改造前的逐行解析实现，仅用于对照基准与结果 by:Leftyer dt:2024-08-06 */
func walkUncached(value reflect.Value, fn func(string, reflect.Value)) {
	typ := value.Type()
	for i := range typ.NumField() {
		field, current := typ.Field(i), value.Field(i)
		if field.Anonymous && current.Kind() == reflect.Struct {
			walkUncached(current, fn)
			continue
		}
		tag := field.Tag.Get("db")
		if idx := strings.IndexByte(tag, ','); idx >= 0 {
			tag = tag[:idx]
		}
		if tag != "" && tag != "-" {
			fn(tag, current)
		}
	}
}

/* collectTags 收集一次遍历产生的列名，用于比对两套实现 by:Leftyer dt:2024-08-06 */
func collectTags(value reflect.Value, walk func(reflect.Value, func(string, reflect.Value))) []string {
	var tags []string
	walk(value, func(tag string, _ reflect.Value) { tags = append(tags, tag) })
	return tags
}

/* TestDBFieldsMatchesUncached 缓存实现与逐行解析必须产出完全相同的列序 by:Leftyer dt:2024-08-06 */
func TestDBFieldsMatchesUncached(t *testing.T) {
	value := reflect.ValueOf(&cacheProbe{}).Elem()
	cached := collectTags(value, walkDBFields)
	uncached := collectTags(value, walkUncached)
	if strings.Join(cached, ",") != strings.Join(uncached, ",") {
		t.Fatalf("列序不一致: cached=%v uncached=%v", cached, uncached)
	}
	/* 内嵌 BaseEntity 的审计字段必须展开，`-` 与无 db 标签的字段必须跳过 */
	joined := "," + strings.Join(cached, ",") + ","
	for _, want := range []string{"id", "ctime", "utime", "isdeleted", "title", "amount"} {
		if !strings.Contains(joined, ","+want+",") {
			t.Fatalf("缺少列 %s: %v", want, cached)
		}
	}
	for _, drop := range []string{"hidden", "legacy"} {
		if strings.Contains(joined, ","+drop+",") {
			t.Fatalf("不该出现的列 %s: %v", drop, cached)
		}
	}
}

/* TestScanDestinationsReusableAcrossRows 缓存只存索引路径，箭头目标必须仍按行取地址 by:Leftyer dt:2024-08-06 */
func TestScanDestinationsReusableAcrossRows(t *testing.T) {
	first, second := &cacheProbe{}, &cacheProbe{}
	d1, d2 := expandStructAllFields(first), expandStructAllFields(second)
	if len(d1) != len(d2) {
		t.Fatalf("行间扫描目标数量不一致: %d vs %d", len(d1), len(d2))
	}
	if d1[0] == d2[0] {
		t.Fatalf("扫描目标复用了同一地址，两行会互相覆盖")
	}
}

/* BenchmarkScanDestinationsCached 命中缓存后的扫描目标组装开销 by:Leftyer dt:2024-08-06 */
func BenchmarkScanDestinationsCached(b *testing.B) {
	for b.Loop() {
		_ = expandStructAllFields(&cacheProbe{})
	}
}

/* BenchmarkScanDestinationsUncached 逐行重新解析标签的开销，作为缓存收益对照 by:Leftyer dt:2024-08-06 */
func BenchmarkScanDestinationsUncached(b *testing.B) {
	for b.Loop() {
		rv := reflect.ValueOf(&cacheProbe{}).Elem()
		var dest []any
		walkUncached(rv, func(_ string, value reflect.Value) {
			dest = append(dest, value.Addr().Interface())
		})
	}
}
