/** kitmapper.go 结构体映射（同名字段拷贝） by:Leftyer dt:2024-08-06 */

package kitmapper

import (
	"log"
	"reflect"
	"sync"

	"github.com/jinzhu/copier"
)

/** mapperPair 一对同名同型字段：源字段索引路径 + 目标字段索引路径 by:Leftyer dt:2024-08-06 */
type mapperPair struct {
	src []int
	dst []int
}

/** mapperPlanKey 缓存键，按类型对区分 by:Leftyer dt:2024-08-06 */
type mapperPlanKey struct {
	src reflect.Type
	dst reflect.Type
}

/** mapperPlanEntry 缓存值；ok=false 表示这对类型只能走 copier，也缓存住避免每次重算 by:Leftyer dt:2024-08-06 */
type mapperPlanEntry struct {
	pairs []mapperPair
	ok    bool
}

/** mapperPlanCache 缓存同名同型标量字段的对照表，列表接口逐行转换不再重复解析 by:Leftyer dt:2024-08-06 */
var mapperPlanCache sync.Map

/** MapperSingle 单条结构体转换，命中对照表则逐字段直搬 by:Leftyer dt:2024-08-06 */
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

/** Mapper Batch 逐元素转换切片，保持输入顺序 by:Leftyer dt:2024-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	if len(src) == 0 {
		return []Dst{}
	}
	dst := make([]Dst, len(src))

	if plan, ok := mapperPlanFor(reflect.TypeFor[Src](), reflect.TypeFor[Dst]()); ok {
		for i := range src {
			srcVal := reflect.ValueOf(src[i])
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

/** mapperCopy 命中对照表时按字段直搬，返回 false 表示该类型对只能交回 copier by:Leftyer dt:2024-08-06 */
func mapperCopy(srcVal, dstVal reflect.Value) bool {
	plan, ok := mapperPlanFor(srcVal.Type(), dstVal.Type())
	if !ok {
		return false
	}
	applyPlan(srcVal, dstVal, plan)
	return true
}

/** applyPlan 逐字段 Set；字段对来自缓存，这里只做取值和赋值 by:Leftyer dt:2024-08-06 */
func applyPlan(srcVal, dstVal reflect.Value, plan []mapperPair) {
	for _, pair := range plan {
		dstVal.FieldByIndex(pair.dst).Set(srcVal.FieldByIndex(pair.src))
	}
}

/** mapperPlanFor 取类型对的字段对照表 by:Leftyer dt:2024-08-06 */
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

/** buildMapperPlan 构建对照表 by:Leftyer dt:2024-08-06 */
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

/** collectMapperPairs 递归展开目标端内嵌结构体，为每个叶子字段找出源端同名同型字段 by:Leftyer dt:2024-08-06 */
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
			continue
		}
		from, found := src.FieldByName(field.Name)
		if !found {
			continue
		}
		if from.Type != field.Type || !plainKind(field.Type.Kind()) {
			return nil, false
		}
		pairs = append(pairs, mapperPair{src: from.Index, dst: dstPath})
	}
	return pairs, true
}

/** appendPath 拼索引路径 by:Leftyer dt:2024-08-06 */
func appendPath(prefix []int, index int) []int {
	path := make([]int, len(prefix)+1)
	copy(path, prefix)
	path[len(prefix)] = index
	return path
}

/** plainKind 赋值语义与 copier 默认行为一致的字段类型 by:Leftyer dt:2024-08-06 */
func plainKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Slice, reflect.Map:
		return true
	}
	return false
}
