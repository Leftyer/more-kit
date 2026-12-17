/** morekit_facade.go 基础工具门面：日期、编码、Excel、模板、映射、网络、单位与通用工具 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"github.com/LeftyerPro/more-kit/internal/kitdate"
	"github.com/LeftyerPro/more-kit/internal/kitencoding"
	"github.com/LeftyerPro/more-kit/internal/kitexcel"
	"github.com/LeftyerPro/more-kit/internal/kitmapper"
	"github.com/LeftyerPro/more-kit/internal/kitnetwork"
	"github.com/LeftyerPro/more-kit/internal/kittemplate"
	"github.com/LeftyerPro/more-kit/internal/kitutility"
)

/** MB 字节转 MB，向下取整；纯换算，不依赖 internal 层 by:Leftyer dt:2024-08-06 */
func MB(bytes uint64) int64 { return int64(bytes / 1024 / 1024) }

/** DateFormatDay 日期格式化 by:Leftyer dt:2024-08-06 */
func DateFormatDay(d string) string { return kitdate.DateFormatDay(d) }

/** ExcelBuild 构建单 Sheet 的 xlsx 字节流 by:Leftyer dt:2024-08-06 */
func ExcelBuild(sheet string, header []any, rows [][]any, widths []int) ([]byte, error) {
	return kitexcel.Build(sheet, header, rows, widths)
}

/** TmplConfig 模板配置 by:Leftyer dt:2024-08-06 */
type TmplConfig = kittemplate.TmplConfig

/** TplLoad 载入模板配置 by:Leftyer dt:2024-08-06 */
func TplLoad(cfg TmplConfig) error { return kittemplate.LoadTpl(cfg) }

/** MapperSingle 单对象字段映射 by:Leftyer dt:2024-08-06 */
func MapperSingle[Src any, Dst any](src Src) Dst { return kitmapper.MapperSingle[Src, Dst](src) }

/** MapperBatch 切片批量字段映射 by:Leftyer dt:2024-08-06 */
func MapperBatch[Src any, Dst any](src []Src) []Dst { return kitmapper.MapperBatch[Src, Dst](src) }

/** NetworkIsPortActivate 本机端口是否已被占用 by:Leftyer dt:2024-08-06 */
func NetworkIsPortActivate(port int) bool { return kitnetwork.IsPortActivate(port) }

/** NetworkGetFreePort 取一个可用端口 by:Leftyer dt:2024-08-06 */
func NetworkGetFreePort() int { return kitnetwork.GetFreePort() }

/** DecodeText 探测并解码文本编码 by:Leftyer dt:2024-08-06 */
func DecodeText(raw []byte) (string, error) { return kitencoding.DecodeText(raw) }

/** EncodeGBK 编码为 GBK 字节流 by:Leftyer dt:2024-08-06 */
func EncodeGBK(s string) ([]byte, error) { return kitencoding.EncodeGBK(s) }

/** AppDataPath 应用数据目录 by:Leftyer dt:2024-08-06 */
func AppDataPath(appName string) (string, error) { return kitutility.AppDataPath(appName) }

/** VersionCompare 版本号比较，cur 小于 latest 返回负值 by:Leftyer dt:2024-08-06 */
func VersionCompare(cur, latest string) int { return kitutility.CompareVersion(cur, latest) }

/** ToString 任意值转字符串 by:Leftyer dt:2024-08-06 */
func ToString(v any) string { return kitutility.ToString(v) }

/** SqlQuote SQL 值转义并加引号 by:Leftyer dt:2024-08-06 */
func SqlQuote(v any) string { return kitutility.SqlQuote(v) }
