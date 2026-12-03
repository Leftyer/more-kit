/* kitencoding.go 文本编码转换（UTF-8/GBK） by:Leftyer dt:2026-09-21 */

package kitencoding

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

/* DecodeText 自动识别编码：去掉 UTF-8 BOM，本身是合法 UTF-8 直接返回，否则按 GBK 解码 by:Leftyer dt:2026-12-03 */
func DecodeText(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		raw = raw[3:]
	}
	if utf8.Valid(raw) {
		return string(raw), nil
	}
	b, _, err := transform.Bytes(simplifiedchinese.GBK.NewDecoder(), raw)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

/* EncodeGBK 把 UTF-8 字符串编码成 GBK 字节 by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}
