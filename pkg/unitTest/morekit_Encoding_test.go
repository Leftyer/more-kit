/** morekit_Encoding_test.go 同域测试合并 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/LeftyerPro/more-kit/internal/kitencryption"
	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/** TestUnit-DecodeText by:Leftyer dt:2024-08-06 */
func TestDecodeText(t *testing.T) {
	fmt.Println(`========== TestDecodeText Begin ==========`)

	/** UTF-8 带 BOM by:Leftyer dt:2024-08-06 */
	if s, err := morekit.DecodeText([]byte{0xEF, 0xBB, 0xBF, 'h', 'i'}); err != nil || s != `hi` {
		t.Fatalf(`UTF-8 BOM 解码失败: %q, %v`, s, err)
	}

	/** GBK 中文 round-trip by:Leftyer dt:2024-08-06 */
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

/** 语言探测用例固定跑在 windows 分支上 by:Leftyer dt:2024-08-06 */
const langOSWindows = `windows`

/** writeFakeGo 创建仅供定位测试使用的平台 Go 可执行文件占位 by:Leftyer dt:2024-08-06 */
func writeFakeGo(t *testing.T, dir string) string {
	t.Helper()
	name := `go`
	if runtime.GOOS == langOSWindows {
		name += `.exe`
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(`test`), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

/** TestLangFindGoCommandPATH 验证 PATH 命中优先于 GOROOT by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandPATH(t *testing.T) {
	dir := t.TempDir()
	want := writeFakeGo(t, dir)
	t.Setenv(`PATH`, dir)
	t.Setenv(`GOROOT`, filepath.Join(t.TempDir(), `unused`))
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`PATH 查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandGOROOT 验证 PATH 未命中时读取显式 GOROOT by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandGOROOT(t *testing.T) {
	root := t.TempDir()
	want := writeFakeGo(t, filepath.Join(root, `bin`))
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, root)
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`GOROOT 查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandDefault 验证 PATH 与 GOROOT 未命中后使用 Windows 默认目录 by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandDefault(t *testing.T) {
	if runtime.GOOS != langOSWindows {
		t.Skip(`当前用例验证 Windows 默认目录分支`)
	}
	local := t.TempDir()
	want := writeFakeGo(t, filepath.Join(local, `Programs`, `Go`, `bin`))
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, ``)
	t.Setenv(`LOCALAPPDATA`, local)
	t.Setenv(`ProgramFiles`, ``)
	got, err := morekit.LangFindGoCommand()
	if err != nil || filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf(`默认目录查找结果错误：got=%q want=%q err=%v`, got, want, err)
	}
}

/** TestLangFindGoCommandNotFound 验证全部未命中时返回包含 PATH 或 GOROOT 的错误 by:Leftyer dt:2024-08-06 */
func TestLangFindGoCommandNotFound(t *testing.T) {
	if runtime.GOOS != langOSWindows {
		t.Skip(`当前用例通过清空 Windows 环境变量构造全部未命中`)
	}
	t.Setenv(`PATH`, t.TempDir())
	t.Setenv(`GOROOT`, ``)
	t.Setenv(`LOCALAPPDATA`, ``)
	t.Setenv(`ProgramFiles`, ``)
	_, err := morekit.LangFindGoCommand()
	want := `未找到 Go，请确认已安装并加入 PATH 或设置 GOROOT`
	if err == nil || err.Error() != want {
		t.Fatalf(`全部未命中错误不符：got=%v want=%q`, err, want)
	}
}

/** encPKCS8PEM 把 PKCS1 私钥转成 openssl genpkey 风格的 PKCS8 PEM by:Leftyer dt:2024-08-06 */
func encPKCS8PEM(t *testing.T, priPEM string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(priPEM))
	if block == nil {
		t.Fatal(`测试私钥 PEM 无效`)
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf(`解析测试私钥失败: %v`, err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf(`转 PKCS8 失败: %v`, err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: `PRIVATE KEY`, Bytes: der}))
}

/** encPKCS1PubPEM 生成 "RSA PUBLIC KEY" 块，老工具链出的就是这种 by:Leftyer dt:2024-08-06 */
func encPKCS1PubPEM(t *testing.T, priPEM string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(priPEM))
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf(`解析测试私钥失败: %v`, err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: `RSA PUBLIC KEY`, Bytes: x509.MarshalPKCS1PublicKey(&key.PublicKey)}))
}

/** TestKitEncryptionRSASignPKCS8 签名与解密必须用同一套私钥解析，PKCS8 不能只验解密 by:Leftyer dt:2024-08-06 */
func TestKitEncryptionRSASignPKCS8(t *testing.T) {
	pri, pub, err := kitencryption.RsaGenerateKey(2048)
	if err != nil {
		t.Fatalf(`生成密钥失败: %v`, err)
	}
	pkcs8 := encPKCS8PEM(t, pri)
	sign, err := kitencryption.RsaSign(`payload`, pkcs8)
	if err != nil {
		t.Fatalf(`PKCS8 私钥签名失败: %v`, err)
	}
	if err := kitencryption.RsaVerify(`payload`, sign, pub); err != nil {
		t.Fatalf(`验签失败: %v`, err)
	}
	cipherText, err := kitencryption.RsaEncrypt(`secret`, pub)
	if err != nil {
		t.Fatalf(`加密失败: %v`, err)
	}
	if plain, err := kitencryption.RsaDecrypt(cipherText, pkcs8); err != nil || plain != `secret` {
		t.Fatalf(`PKCS8 私钥解密不符: %q %v`, plain, err)
	}
}

/** TestKitEncryptionRSAPKCS1Pub PKCS1 公钥块也要能加密与验签，不能只认 PKIX by:Leftyer dt:2024-08-06 */
func TestKitEncryptionRSAPKCS1Pub(t *testing.T) {
	pri, pub, err := kitencryption.RsaGenerateKey(2048)
	if err != nil {
		t.Fatalf(`生成密钥失败: %v`, err)
	}
	pkcs1Pub := encPKCS1PubPEM(t, pri)
	cipherText, err := kitencryption.RsaEncrypt(`secret`, pkcs1Pub)
	if err != nil {
		t.Fatalf(`PKCS1 公钥加密失败: %v`, err)
	}
	if plain, err := kitencryption.RsaDecrypt(cipherText, pri); err != nil || plain != `secret` {
		t.Fatalf(`解密不符: %q %v`, plain, err)
	}
	sign, err := kitencryption.RsaSign(`payload`, pri)
	if err != nil {
		t.Fatalf(`签名失败: %v`, err)
	}
	if err := kitencryption.RsaVerify(`payload`, sign, pkcs1Pub); err != nil {
		t.Fatalf(`PKCS1 公钥验签失败: %v`, err)
	}
	if err := kitencryption.RsaVerify(`payload`, sign, pub); err != nil {
		t.Fatalf(`PKIX 公钥验签失败: %v`, err)
	}
}

/** TestKitEncryptionArgon2RejectsVariant 非 argon2id 变体要明确报错，不能笼统当成密码错 by:Leftyer dt:2024-08-06 */
func TestKitEncryptionArgon2RejectsVariant(t *testing.T) {
	hash, err := kitencryption.Argon2idHash(`pwd`)
	if err != nil {
		t.Fatalf(`生成哈希失败: %v`, err)
	}
	if ok, err := kitencryption.Argon2idVerify(`pwd`, hash); err != nil || !ok {
		t.Fatalf(`正常哈希应校验通过: ok=%v err=%v`, ok, err)
	}
	if _, err := kitencryption.Argon2idVerify(`pwd`, strings.Replace(hash, `$argon2id$`, `$argon2i$`, 1)); err == nil || !strings.Contains(err.Error(), `variant`) {
		t.Fatalf(`期望变体错误，实际 %v`, err)
	}
}
