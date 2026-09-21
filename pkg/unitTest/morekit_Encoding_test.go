/*
 * morekit_Encoding_test.go Test-define
 * by:Leftyer
 * dt:2026-09-21
 */
package unitTest

import (
	"fmt"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* TestUnit-DecodeText by:Leftyer dt:2026-09-21 */
func TestDecodeText(t *testing.T) {
	fmt.Println(`========== TestDecodeText Begin ==========`)

	/* UTF-8 带 BOM */
	if s, err := morekit.DecodeText([]byte{0xEF, 0xBB, 0xBF, 'h', 'i'}); err != nil || s != "hi" {
		t.Fatalf("UTF-8 BOM 解码失败: %q, %v", s, err)
	}

	/* GBK 中文 round-trip */
	gbk, err := morekit.EncodeGBK("中文测试")
	if err != nil {
		t.Fatal(err)
	}
	s, err := morekit.DecodeText(gbk)
	if err != nil || s != "中文测试" {
		t.Fatalf("GBK 解码失败: %q, %v", s, err)
	}
	fmt.Printf(`GBK round-trip:=>%s`+"\n", s)
	fmt.Println(`========== TestDecodeText End ==========`)
}

/* TestUnit-EncodeGBK by:Leftyer dt:2026-09-21 */
func TestEncodeGBK(t *testing.T) {
	fmt.Println(`========== TestEncodeGBK Begin ==========`)
	b, err := morekit.EncodeGBK("中文")
	if err != nil || len(b) != 4 {
		t.Fatalf("GBK 编码失败: %x, %v", b, err)
	}
	fmt.Printf(`GBK bytes:=>%x`+"\n", b)
	fmt.Println(`========== TestEncodeGBK End ==========`)
}
