/** main_mapper.go 映射子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** 命令行映射演示的示例实体 by:Leftyer dt:2024-08-06 */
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

/** 结构映射演示的子命令调度器 by:Leftyer dt:2024-08-06 */
func runMapper(fs *flag.FlagSet) {
	_ = fs.Parse(os.Args[2:])
	if boolFlag(fs, `single`, `single`) {
		src := MapperDemoSrc{ID: `MAP_001`, Text: `单对象转换测试`, Num: 123}
		dst := morekit.MapperSingle[MapperDemoSrc, MapperDemoDst](src)
		fmt.Println(`MapperSingle Result:`, fmt.Sprintf(`%+v`, dst))
	}
	if boolFlag(fs, `batch`, `single`) {
		srcList := []MapperDemoSrc{
			{ID: `MAP_001`, Text: `批量测试1`, Num: 10},
			{ID: `MAP_002`, Text: `批量测试2`, Num: 20},
		}
		dstList := morekit.MapperBatch[MapperDemoSrc, MapperDemoDst](srcList)
		fmt.Println(`MapperBatch Result:`, fmt.Sprintf(`%+v`, dstList))
	}
}

/** 注册映射器子命令标志 by:Leftyer dt:2024-08-06 */
func defineMapperFlags(fs *flag.FlagSet) {
	fs.Bool(`single`, false, `单对象结构体转换演示`)
	fs.Bool(`batch`, false, `结构体切片批量转换演示`)
}
