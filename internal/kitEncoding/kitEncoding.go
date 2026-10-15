/*
 * kitencoding.go Encoding-difine
 * by:Leftyer
 * dt:2026-09-21
 */
package kitencoding

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

/* Auto-detect text encoding: strip UTF-8 BOM, pass through valid UTF-8, otherwise decode as GBK by:Leftyer dt:2026-09-21 */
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

/* Encode UTF-8 string into GBK bytes by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}
