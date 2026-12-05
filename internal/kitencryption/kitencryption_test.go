/* kitencryption_test.go 非对称签名密钥格式兼容与 Argon2 变体校验用例 by:Leftyer dt:2024-08-06 */

package kitencryption

import (
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
)

/* pkcs8PrivatePem 把私钥转成 openssl genpkey 风格的 PKCS8 PEM by:Leftyer dt:2024-08-06 */
func pkcs8PrivatePem(t *testing.T, priPem string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(priPem))
	if block == nil {
		t.Fatal("测试私钥 PEM 无效")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("解析测试私钥失败: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("转 PKCS8 失败: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

/* pkcs1PublicPem 生成 "RSA PUBLIC KEY" 块，老工具链出的就是这种 by:Leftyer dt:2024-08-06 */
func pkcs1PublicPem(t *testing.T, priPem string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(priPem))
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("解析测试私钥失败: %v", err)
	}
	der := x509.MarshalPKCS1PublicKey(&key.PublicKey)
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: der}))
}

/* TestRsaSignAcceptsPKCS8 签名与解密必须用同一套私钥解析，PKCS8 私钥不能只验签能过、签名却报错 by:Leftyer dt:2024-08-06 */
func TestRsaSignAcceptsPKCS8(t *testing.T) {
	pri, pub, err := RsaGenerateKey(2048)
	if err != nil {
		t.Fatalf("生成密钥失败: %v", err)
	}
	pkcs8 := pkcs8PrivatePem(t, pri)
	sign, err := RsaSign("payload", pkcs8)
	if err != nil {
		t.Fatalf("PKCS8 私钥签名失败: %v", err)
	}
	if err := RsaVerify("payload", sign, pub); err != nil {
		t.Fatalf("验签失败: %v", err)
	}
	cipherText, err := RsaEncrypt("secret", pub)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	if plain, err := RsaDecrypt(cipherText, pkcs8); err != nil || plain != "secret" {
		t.Fatalf("PKCS8 私钥解密不符: %q %v", plain, err)
	}
}

/* TestRsaAcceptPKCS1PublicKey PKCS1 公钥块也要能加密与验签，不能只认 PKIX by:Leftyer dt:2024-08-06 */
func TestRsaAcceptPKCS1PublicKey(t *testing.T) {
	pri, pub, err := RsaGenerateKey(2048)
	if err != nil {
		t.Fatalf("生成密钥失败: %v", err)
	}
	pkcs1Pub := pkcs1PublicPem(t, pri)
	cipherText, err := RsaEncrypt("secret", pkcs1Pub)
	if err != nil {
		t.Fatalf("PKCS1 公钥加密失败: %v", err)
	}
	if plain, err := RsaDecrypt(cipherText, pri); err != nil || plain != "secret" {
		t.Fatalf("解密不符: %q %v", plain, err)
	}
	sign, err := RsaSign("payload", pri)
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	if err := RsaVerify("payload", sign, pkcs1Pub); err != nil {
		t.Fatalf("PKCS1 公钥验签失败: %v", err)
	}
	if err := RsaVerify("payload", sign, pub); err != nil {
		t.Fatalf("PKIX 公钥验签失败: %v", err)
	}
}

/* TestArgon2VerifyRejectsOtherVariant 非 argon2id 变体要明确报错，不能笼统当成密码错 by:Leftyer dt:2024-08-06 */
func TestArgon2VerifyRejectsOtherVariant(t *testing.T) {
	hash, err := Argon2idHash("pwd")
	if err != nil {
		t.Fatalf("生成哈希失败: %v", err)
	}
	ok, err := Argon2idVerify("pwd", hash)
	if err != nil || !ok {
		t.Fatalf("正常哈希应校验通过: ok=%v err=%v", ok, err)
	}
	other := strings.Replace(hash, "$argon2id$", "$argon2i$", 1)
	if _, err := Argon2idVerify("pwd", other); err == nil || !strings.Contains(err.Error(), "variant") {
		t.Fatalf("期望变体错误，实际 %v", err)
	}
}
