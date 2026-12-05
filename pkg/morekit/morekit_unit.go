/* morekit_unit.go 单位换算门面 by:Leftyer dt:2024-08-06 */

package morekit

/*---------------  单位换算 ---------------*/

/* MB 字节转 MB，向下取整；纯换算，不依赖 internal 层 by:Leftyer dt:2024-08-06 */
func MB(bytes uint64) int64 { return int64(bytes / 1024 / 1024) }
