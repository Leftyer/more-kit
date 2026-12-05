/* mapper_nil_test.go 批量映射遇 nil 指针元素 by:Leftyer dt:2024-08-06 */

package kitmapper

import "testing"

/* kitNilSrc 源结构体，字段全是标量，保证能命中对照表快路径 */
type kitNilSrc struct {
	Id   int64
	Name string
}

/* kitNilDst 目标结构体，字段与源同型同名 */
type kitNilDst struct {
	Id   int64
	Name string
}

/* TestMapperBatchNilElement 整批快路径遇 nil 指针元素不得 panic，且该位置保持零值 by:Leftyer dt:2024-08-06 */
func TestMapperBatchNilElement(t *testing.T) {
	src := []*kitNilSrc{{Id: 1, Name: "a"}, nil, {Id: 3, Name: "c"}}
	dst := MapperBatch[*kitNilSrc, kitNilDst](src)
	if len(dst) != 3 {
		t.Fatalf("长度应为 3，实际 %d", len(dst))
	}
	if dst[0].Id != 1 || dst[0].Name != "a" {
		t.Fatalf("首元素映射错误: %+v", dst[0])
	}
	if dst[1].Id != 0 || dst[1].Name != "" {
		t.Fatalf("nil 元素应保持零值，实际 %+v", dst[1])
	}
	if dst[2].Id != 3 || dst[2].Name != "c" {
		t.Fatalf("末元素映射错误: %+v", dst[2])
	}
}

/* TestMapperSingleNilPointer 单条路径 nil 指针同样返回零值，与批量行为一致 by:Leftyer dt:2024-08-06 */
func TestMapperSingleNilPointer(t *testing.T) {
	dst := MapperSingle[*kitNilSrc, kitNilDst](nil)
	if dst.Id != 0 || dst.Name != "" {
		t.Fatalf("nil 入参应返回零值，实际 %+v", dst)
	}
}
