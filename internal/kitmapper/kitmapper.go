/* kitmapper.go Mapper-define by:Leftyer dt:2025-11-01 */

package kitmapper

import (
	"log"
	"reflect"

	"github.com/jinzhu/copier"
)

/** Mapper Single-define by:Leftyer dt: 2026-08-06 */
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
	}

	if err := copier.Copy(dstVal.Addr().Interface(), src); err != nil {
		log.Printf("[MapperSingle][ERROR] 字段映射不完整: %v", err)
	}
	return dst
}

/** Mapper Batch 逐元素转换切片，保持输入顺序 by:Leftyer dt: 2026-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	if len(src) == 0 {
		return []Dst{}
	}
	dst := make([]Dst, len(src))
	for i := range src {
		dst[i] = MapperSingle[Src, Dst](src[i])
	}
	return dst
}
