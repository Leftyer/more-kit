/** morekit_encoding.go 文本编码转换门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitencoding"
)

/**---------------  编码转换 ---------------*/

/** Encoding-DecodeText by:Leftyer dt:2024-08-06 */
func DecodeText(raw []byte) (string, error) {
	return kitencoding.DecodeText(raw)
}

/** Encoding-EncodeGBK by:Leftyer dt:2024-08-06 */
func EncodeGBK(s string) ([]byte, error) {
	return kitencoding.EncodeGBK(s)
}
