/* morekit_mapper.go 结构体映射门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitmapper"
)

/*---------------  Mapper Area ---------------*/
/** MapperSingle 单对象转换 by:Leftyer dt:2026-08-06 */
func MapperSingle[Src any, Dst any](src Src) Dst {
	return kitmapper.MapperSingle[Src, Dst](src)
}

/** MapperBatch 切片批量转换 by:Leftyer dt:2026-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst {
	return kitmapper.MapperBatch[Src, Dst](src)
}
