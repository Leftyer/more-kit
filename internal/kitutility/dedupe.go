/** dedupe.go 保序去重小工具，仓储与门面共用同一实现 by:Leftyer dt:2026-12-22 */

package kitutility

/** UniqueNonEmpty 保序去重并丢弃零值：zero 跳过、重复取首次出现位置；复合键由调用方拼接后传入，长度预分配避免多次扩容 by:Leftyer dt:2026-12-22 */
func UniqueNonEmpty[T comparable](in []T, zero T) []T {
	seen := make(map[T]struct{}, len(in))
	out := make([]T, 0, len(in))
	for _, v := range in {
		if v == zero {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
