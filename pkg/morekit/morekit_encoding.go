/* morekit_encoding.go 文本编码转换门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitencoding"
)

/*---------------  Encoding Area ---------------*/

/* Encoding-DecodeText by:Leftyer dt:2026-09-21 */
func DecodeText(raw []byte) (string, error) {
	return kitencoding.DecodeText(raw)
}

/* Encoding-EncodeGBK by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return kitencoding.EncodeGBK(s)
}
