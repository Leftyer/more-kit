/*
 * main_mapper.go main-difine
 * by:Leftyer
 * dt:2026-08-07
 */
package main

import (
	"flag"
	"fmt"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

// 测试实体用于命令行转换演示
type MapperDemoSrc struct {
	ID   string
	Text string
	Num  int
}
type MapperDemoDst struct {
	ID   string
	Text string
	Num  int
}

/* Mapper by:Leftyer dt:2026-08-07 */
func runMapper(fs *flag.FlagSet) {
	noFlag := fs.NFlag() == 0
	check := func(name string) bool {
		f := fs.Lookup(name)
		if f == nil {
			return false
		}
		if noFlag {
			return name == "single"
		}
		return f.Value.(flag.Getter).Get().(bool)
	}

	if check("single") {
		src := MapperDemoSrc{ID: "MAP_001", Text: "单对象转换测试", Num: 123}
		dst := morekit.MapperSingle[MapperDemoSrc, MapperDemoDst](src)
		fmt.Printf("MapperSingle Result:\n%+v\n", dst)
	}
	if check("batch") {
		srcList := []MapperDemoSrc{
			{ID: "MAP_001", Text: "批量测试1", Num: 10},
			{ID: "MAP_002", Text: "批量测试2", Num: 20},
		}
		dstList := morekit.MapperBatch[MapperDemoSrc, MapperDemoDst](srcList)
		fmt.Printf("MapperBatch Result:\n%+v\n", dstList)
	}
}

/* Mapper-flags by:Leftyer dt:2026-08-07 */
func defineMapperFlags(fs *flag.FlagSet) {
	fs.Bool("single", false, "单对象结构体转换演示")
	fs.Bool("batch", false, "结构体切片批量转换演示")
}
