/** kitencryption_rsa_test.go 非对称签名密钥格式兼容与 Argon2 变体校验 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/internal/kitencryption"
)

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
