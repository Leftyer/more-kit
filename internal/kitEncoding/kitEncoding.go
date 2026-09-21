/*
 * kitEncoding.go Encoding-difine
 * by:Leftyer
 * dt:2026-09-21
 */
package kitEncoding

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

/* Encoding-DecodeText by:Leftyer dt:2026-09-21
 * 自动识别文本编码：去掉 UTF-8 BOM，合法 UTF-8 直接使用，否则按 GBK 解码 */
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

/* Encoding-EncodeGBK by:Leftyer dt:2026-09-21 将 UTF-8 文本编码为 GBK 字节 */
func EncodeGBK(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}
