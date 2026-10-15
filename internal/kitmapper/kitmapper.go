/*
 * kitmapper.go Mapper-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitmapper

import (
	"reflect"

	"github.com/jinzhu/copier"
)

/** Mapper Single-difine by:Leftyer dt: 2026-08-06 */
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

	_ = copier.Copy(dstVal.Addr().Interface(), src)
	return dst
}

/** Mapper Single-difine by:Leftyer dt: 2026-08-06 */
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
