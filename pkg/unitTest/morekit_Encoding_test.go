/** morekit_Encoding_test.go 文本解码与 GBK 编码用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unicode/utf16"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/** TestUnit-DecodeText by:Leftyer dt:2024-08-06 */
func TestDecodeText(t *testing.T) {
	fmt.Println(`========== TestDecodeText Begin ==========`)

	/** UTF-8 带 BOM */
	if s, err := morekit.DecodeText([]byte{0xEF, 0xBB, 0xBF, 'h', 'i'}); err != nil || s != `hi` {
		t.Fatalf(`UTF-8 BOM 解码失败: %q, %v`, s, err)
	}

	/** GBK 中文 round-trip */
	gbk, err := morekit.EncodeGBK(`中文测试`)
	if err != nil {
		t.Fatal(err)
	}
	s, err := morekit.DecodeText(gbk)
	if err != nil || s != `中文测试` {
		t.Fatalf(`GBK 解码失败: %q, %v`, s, err)
	}
	fmt.Println(`GBK round-trip:=>`, s)
	fmt.Println(`========== TestDecodeText End ==========`)
}

/** TestUnit-EncodeGBK by:Leftyer dt:2024-08-06 */
func TestEncodeGBK(t *testing.T) {
	fmt.Println(`========== TestEncodeGBK Begin ==========`)
	b, err := morekit.EncodeGBK(`中文`)
	if err != nil || len(b) != 4 {
		t.Fatalf(`GBK 编码失败: %x, %v`, b, err)
	}
	fmt.Println(`GBK bytes:=>` + fmt.Sprintf(`%x`, b))
	fmt.Println(`========== TestEncodeGBK End ==========`)
}

/** kitUTF16Bytes 按给定字节序把字符串编成 UTF-16 码元，并在头部拼上对应 BOM by:Leftyer dt:2024-08-06 */
func kitUTF16Bytes(s string, order binary.ByteOrder) []byte {
	units := utf16.Encode([]rune(s))
	raw := make([]byte, 2+len(units)*2)
	if order == binary.LittleEndian {
		raw[0], raw[1] = 0xFF, 0xFE
	} else {
		raw[0], raw[1] = 0xFE, 0xFF
	}
	for i, u := range units {
		order.PutUint16(raw[2+i*2:], u)
	}
	return raw
}

/** TestDecodeTextUTF16BOM 记事本“Unicode”与“Unicode big endian”两种 BOM 都要解出原文 by:Leftyer dt:2024-08-06 */
func TestDecodeTextUTF16BOM(t *testing.T) {
	const want = `中文测试 A1`
	for _, order := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		got, err := morekit.DecodeText(kitUTF16Bytes(want, order))
		if err != nil {
			t.Fatalf(`解码失败: %v`, err)
		}
		if got != want {
			t.Fatalf(`解码结果=%q want %q`, got, want)
		}
	}
}

/** TestDecodeTextUTF16OddBytes UTF-16 主体字节数为奇数时必须报错，不能悄悄丢弃末尾字节 by:Leftyer dt:2024-08-06 */
func TestDecodeTextUTF16OddBytes(t *testing.T) {
	raw := append([]byte{0xFF, 0xFE}, []byte(`abc`)...)
	if _, err := morekit.DecodeText(raw); err == nil {
		t.Fatal(`奇数字节应报错`)
	}
}
