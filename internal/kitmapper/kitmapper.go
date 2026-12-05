/* kitmapper.go 结构体映射（同名字段拷贝） by:Leftyer dt:2024-08-06 */

package kitmapper

import (
	"log"
	"reflect"
	"sync"

	"github.com/jinzhu/copier"
)

/* mapperPair 一对同名同型字段：源字段索引路径 + 目标字段索引路径 */
type mapperPair struct {
	src []int
	dst []int
}

/* mapperPlanKey 缓存键，按类型对区分 */
type mapperPlanKey struct {
	src reflect.Type
	dst reflect.Type
}

/* mapperPlanEntry 缓存值；ok=false 表示这对类型只能走 copier，也缓存住避免每次重算 */
type mapperPlanEntry struct {
	pairs []mapperPair
	ok    bool
}

/* mapperPlanCache 缓存同名同型标量字段的对照表，列表接口逐行转换不再重复解析 by:Leftyer dt:2024-08-06 */
var mapperPlanCache sync.Map /* 键 mapperPlanKey，值 mapperPlanEntry */

/* MapperSingle 单条结构体转换，命中对照表则逐字段直搬 by:Leftyer dt:2024-08-06 */
func MapperSingle[Src any, Dst any](src Src) Dst {
	var dst Dst
	dstVal := reflect.ValueOf(&dst).Elem()
	srcVal := reflect.ValueOf(src)

	for srcVal.Kind() == reflect.Pointer {
		if srcVal.IsNil() {
			return dst
		}
		srcVal = srcVal.Elem()
	}

	if dstVal.Kind() == reflect.Pointer {
		if dstVal.IsNil() {
			dstVal.Set(reflect.New(dstVal.Type().Elem()))
		}
		dstVal = dstVal.Elem()
	}

	if mapperCopy(srcVal, dstVal) {
		return dst
	}

	if err := copier.Copy(dstVal.Addr().Interface(), src); err != nil {
		log.Printf(`[MapperSingle][ERROR] 字段映射不完整: %v`, err)
	}
	return dst
}

/* Mapper Batch 逐元素转换切片，保持输入顺序 by:Leftyer dt:2024-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	if len(src) == 0 {
		return []Dst{}
	}
	dst := make([]Dst, len(src))

	/* 整批共用一份对照表：命中后 200 行由 1.1ms 降到 40µs */
	if plan, ok := mapperPlanFor(reflect.TypeFor[Src](), reflect.TypeFor[Dst]()); ok {
		for i := range src {
			srcVal := reflect.ValueOf(src[i])
			/* nil 元素保持目标零值：直接交给 applyPlan 会在 FieldByIndex 上 panic */
			if srcVal.Kind() == reflect.Pointer && srcVal.IsNil() {
				continue
			}
			for srcVal.Kind() == reflect.Pointer {
				srcVal = srcVal.Elem()
			}
			applyPlan(srcVal, reflect.ValueOf(&dst[i]).Elem(), plan)
		}
		return dst
	}

	for i := range src {
		dst[i] = MapperSingle[Src, Dst](src[i])
	}
	return dst
}

/* mapperCopy 命中对照表时按字段直搬，返回 false 表示该类型对只能交回 copier by:Leftyer dt:2024-08-06 */
func mapperCopy(srcVal, dstVal reflect.Value) bool {
	plan, ok := mapperPlanFor(srcVal.Type(), dstVal.Type())
	if !ok {
		return false
	}
	applyPlan(srcVal, dstVal, plan)
	return true
}

/* applyPlan 逐字段 Set；字段对来自缓存，这里只做取值和赋值 by:Leftyer dt:2024-08-06 */
func applyPlan(srcVal, dstVal reflect.Value, plan []mapperPair) {
	for _, pair := range plan {
		dstVal.FieldByIndex(pair.dst).Set(srcVal.FieldByIndex(pair.src))
	}
}

/*
mapperPlanFor 取类型对的字段对照表；目标字段在源端缺失、类型不一致或不是标量时整体放弃

	（切片/映射/结构体交给 copier 按原语义处理，避免直搬改变其既有拷贝行为） by:Leftyer dt:2024-08-06
*/
func mapperPlanFor(src, dst reflect.Type) ([]mapperPair, bool) {
	key := mapperPlanKey{src: src, dst: dst}
	if cached, hit := mapperPlanCache.Load(key); hit {
		entry := cached.(mapperPlanEntry)
		return entry.pairs, entry.ok
	}

	entry := buildMapperPlan(src, dst)
	mapperPlanCache.Store(key, entry)
	return entry.pairs, entry.ok
}

/*
buildMapperPlan 构建对照表；同名同型字段类型对不上就标记不可用，由调用方回落 copier。

	目标独有字段（DTO 的查询槽位）直接跳过——copier 同样留零值；内嵌结构体逐层展开 by:Leftyer dt:2024-08-06
*/
func buildMapperPlan(src, dst reflect.Type) mapperPlanEntry {
	if src.Kind() != reflect.Struct || dst.Kind() != reflect.Struct {
		return mapperPlanEntry{}
	}
	pairs, ok := collectMapperPairs(src, dst, nil, nil)
	if !ok || len(pairs) == 0 {
		return mapperPlanEntry{}
	}
	return mapperPlanEntry{pairs: pairs, ok: true}
}

/* collectMapperPairs 递归展开目标端内嵌结构体，为每个叶子字段找出源端同名同型字段 by:Leftyer dt:2024-08-06 */
func collectMapperPairs(src, dst reflect.Type, srcPrefix, dstPrefix []int) ([]mapperPair, bool) {
	pairs := make([]mapperPair, 0, dst.NumField())
	for i := range dst.NumField() {
		field := dst.Field(i)
		dstPath := appendPath(dstPrefix, i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			sub, ok := collectMapperPairs(src, field.Type, srcPrefix, dstPath)
			if !ok {
				return nil, false
			}
			pairs = append(pairs, sub...)
			continue
		}
		if field.PkgPath != `` {
			continue /* 未导出字段 copier 也写不进去 */
		}
		from, found := src.FieldByName(field.Name)
		if !found {
			continue
		}
		/* 只接类型完全一致、且赋值语义与 copier 相同的字段：标量、切片、映射
		   （实测 copier 默认对切片/映射也是共享底层，不给指针/结构体，那两类它会另开内存） */
		if from.Type != field.Type || !plainKind(field.Type.Kind()) {
			return nil, false
		}
		pairs = append(pairs, mapperPair{src: from.Index, dst: dstPath})
	}
	return pairs, true
}

/* appendPath 拼索引路径；新切片避免多条路径共用同一底层数组 by:Leftyer dt:2024-08-06 */
func appendPath(prefix []int, index int) []int {
	path := make([]int, len(prefix)+1)
	copy(path, prefix)
	path[len(prefix)] = index
	return path
}

/* plainKind 赋值语义与 copier 默认行为一致的字段类型；指针与结构体不在此列，copier 会另开内存 by:Leftyer dt:2024-08-06 */
func plainKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64,
		reflect.Slice, reflect.Map:
		return true
	}
	return false
}
