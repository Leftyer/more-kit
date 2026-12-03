/* kitencoding.go 文本编码转换（UTF-8/UTF-16/GBK） by:Leftyer dt:2026-09-21 */

package kitencoding

import (
	"encoding/binary"
	"errors"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

/* DecodeText 自动识别编码：UTF-16 BOM 按字节序解码，其余去 UTF-8 BOM，合法 UTF-8 直返，否则按 GBK 解码 by:Leftyer dt:2026-12-04 */
func DecodeText(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	/* 记事本“Unicode”与 Excel 导出的 CSV 都是 UTF-16 带 BOM，不走这条分支中文会整段乱码 */
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		return decodeUTF16(raw[2:], binary.LittleEndian)
	}
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		return decodeUTF16(raw[2:], binary.BigEndian)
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

/* decodeUTF16 按给定字节序解码 UTF-16 码元序列 by:Leftyer dt:2026-12-04 */
func decodeUTF16(raw []byte, order binary.ByteOrder) (string, error) {
	if len(raw)%2 != 0 {
		return "", errors.New("UTF-16 内容字节数为奇数，无法解码")
	}
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = order.Uint16(raw[i*2:])
	}
	return string(utf16.Decode(units)), nil
}

/* EncodeGBK 把 UTF-8 字符串编码成 GBK 字节 by:Leftyer dt:2026-09-21 */
func EncodeGBK(s string) ([]byte, error) {
	return simplifiedchinese.GBK.NewEncoder().Bytes([]byte(s))
}
