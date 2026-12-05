/* morekit_Encryption_test.go 摘要、对称/非对称加密与口令散列用例 by:Leftyer dt:2024-08-06 */

package unitTest

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"strings"
	"testing"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* 加解密用例的固定素材：明文、口令、AES 密钥、DES 密钥、RSA 主题 */
const (
	encPlainText   = "hello,kit"
	encBenchKey    = "bench-kit"
	encAESKey      = "0123456789abcdef0123456789abcdef"
	encDESKey      = "8bytekey"
	encRSABenchKey = "bench-kit-rsa"
)

/* TestUnit-EncMd5 by:Leftyer dt:2024-08-06 */
func TestEncMd5(t *testing.T) {
	fmt.Println(`========== TestEncMd5 Begin ==========`)
	in := encPlainText
	out := morekit.EncMd5(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("md5 empty")
	}
	if len(out) != 32 {
		t.Fatal("md5 length err")
	}
	fmt.Println(`========== TestEncMd5 End ==========`)
}

/* TestBenchmark-EncMd5 by:Leftyer dt:2024-08-06 */
func BenchmarkEncMd5(b *testing.B) {
	fmt.Println(`========== BenchmarkEncMd5 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncMd5(in)
	}
	fmt.Println(`========== BenchmarkEncMd5 End ==========`)
}

/* TestUnit-EncSha1 by:Leftyer dt:2024-08-06 */
func TestEncSha1(t *testing.T) {
	fmt.Println(`========== TestEncSha1 Begin ==========`)
	in := encPlainText
	out := morekit.EncSha1(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("sha1 empty")
	}
	if len(out) != 40 {
		t.Fatal("sha1 length err")
	}
	fmt.Println(`========== TestEncSha1 End ==========`)
}

/* TestBenchmark-EncSha1 by:Leftyer dt:2024-08-06 */
func BenchmarkEncSha1(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha1 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha1(in)
	}
	fmt.Println(`========== BenchmarkEncSha1 End ==========`)
}

/* TestUnit-EncSha256 by:Leftyer dt:2024-08-06 */
func TestEncSha256(t *testing.T) {
	fmt.Println(`========== TestEncSha256 Begin ==========`)
	in := encPlainText
	out := morekit.EncSha256(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("sha256 empty")
	}
	if len(out) != 64 {
		t.Fatal("sha256 length err")
	}
	fmt.Println(`========== TestEncSha256 End ==========`)
}

/* TestBenchmark-EncSha256 by:Leftyer dt:2024-08-06 */
func BenchmarkEncSha256(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha256 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha256(in)
	}
	fmt.Println(`========== BenchmarkEncSha256 End ==========`)
}

/* TestUnit-EncSha512 by:Leftyer dt:2024-08-06 */
func TestEncSha512(t *testing.T) {
	fmt.Println(`========== TestEncSha512 Begin ==========`)
	in := encPlainText
	out := morekit.EncSha512(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("sha512 empty")
	}
	if len(out) != 128 {
		t.Fatal("sha512 length err")
	}
	fmt.Println(`========== TestEncSha512 End ==========`)
}

/* TestBenchmark-EncSha512 by:Leftyer dt:2024-08-06 */
func BenchmarkEncSha512(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha512 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha512(in)
	}
	fmt.Println(`========== BenchmarkEncSha512 End ==========`)
}

/* TestUnit-EncHmacSha256 by:Leftyer dt:2024-08-06 */
func TestEncHmacSha256(t *testing.T) {
	fmt.Println(`========== TestEncHmacSha256 Begin ==========`)
	in := encPlainText
	key := "secret-key"
	out := morekit.EncHmacSha256(in, key)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Key:=>%s`+"\n", key)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("hmac-sha256 empty")
	}
	if len(out) != 64 {
		t.Fatal("hmac-sha256 length err")
	}
	fmt.Println(`========== TestEncHmacSha256 End ==========`)
}

/* TestBenchmark-EncHmacSha256 by:Leftyer dt:2024-08-06 */
func BenchmarkEncHmacSha256(b *testing.B) {
	fmt.Println(`========== BenchmarkEncHmacSha256 Begin ==========`)
	in := encBenchKey
	key := "bench-key"
	for b.Loop() {
		_ = morekit.EncHmacSha256(in, key)
	}
	fmt.Println(`========== BenchmarkEncHmacSha256 End ==========`)
}

/* TestUnit-EncHmacSha512 by:Leftyer dt:2024-08-06 */
func TestEncHmacSha512(t *testing.T) {
	fmt.Println(`========== TestEncHmacSha512 Begin ==========`)
	in := encPlainText
	key := "secret-key"
	out := morekit.EncHmacSha512(in, key)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Key:=>%s`+"\n", key)
	fmt.Printf(`Output:=>%s`+"\n", out)
	if out == "" {
		t.Fatal("hmac-sha512 empty")
	}
	if len(out) != 128 {
		t.Fatal("hmac-sha512 length err")
	}
	fmt.Println(`========== TestEncHmacSha512 End ==========`)
}

/* TestBenchmark-EncHmacSha512 by:Leftyer dt:2024-08-06 */
func BenchmarkEncHmacSha512(b *testing.B) {
	fmt.Println(`========== BenchmarkEncHmacSha512 Begin ==========`)
	in := encBenchKey
	key := "bench-key"
	for b.Loop() {
		_ = morekit.EncHmacSha512(in, key)
	}
	fmt.Println(`========== BenchmarkEncHmacSha512 End ==========`)
}

/* TestUnit-EncAesGcm by:Leftyer dt:2024-08-06 */
func TestEncAesGcm(t *testing.T) {
	fmt.Println(`========== TestEncAesGcm Begin ==========`)
	in := "hello,kit-aes-gcm"
	key := encAESKey
	ciphertext, err := morekit.EncAesGcmEncrypt(in, key)
	if err != nil {
		t.Fatalf("aes-gcm encrypt err:%v", err)
	}
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Key:=>%s`+"\n", key)
	fmt.Printf(`CipherText:=>%s`+"\n", ciphertext)
	plaintext, err := morekit.EncAesGcmDecrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("aes-gcm decrypt err:%v", err)
	}
	fmt.Printf(`PlainText:=>%s`+"\n", plaintext)
	if plaintext != in {
		t.Fatal("aes-gcm decrypt mismatch")
	}
	fmt.Println(`========== TestEncAesGcm End ==========`)
}

/* TestBenchmark-EncAesGcmEncrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncAesGcmEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesGcmEncrypt Begin ==========`)
	in := "bench-kit-aes-gcm-data"
	key := encAESKey
	for b.Loop() {
		_, _ = morekit.EncAesGcmEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncAesGcmEncrypt End ==========`)
}

/* TestBenchmark-EncAesGcmDecrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncAesGcmDecrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesGcmDecrypt Begin ==========`)
	in := "bench-kit-aes-gcm-data"
	key := encAESKey
	ciphertext, _ := morekit.EncAesGcmEncrypt(in, key)
	for b.Loop() {
		_, _ = morekit.EncAesGcmDecrypt(ciphertext, key)
	}
	fmt.Println(`========== BenchmarkEncAesGcmDecrypt End ==========`)
}

/* TestUnit-EncAesCbc by:Leftyer dt:2024-08-06 */
func TestEncAesCbc(t *testing.T) {
	fmt.Println(`========== TestEncAesCbc Begin ==========`)
	in := "hello,kit-aes-cbc"
	key := encAESKey
	ciphertext, err := morekit.EncAesCbcEncrypt(in, key)
	if err != nil {
		t.Fatalf("aes-cbc encrypt err:%v", err)
	}
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Key:=>%s`+"\n", key)
	fmt.Printf(`CipherText:=>%s`+"\n", ciphertext)
	plaintext, err := morekit.EncAesCbcDecrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("aes-cbc decrypt err:%v", err)
	}
	fmt.Printf(`PlainText:=>%s`+"\n", plaintext)
	if plaintext != in {
		t.Fatal("aes-cbc decrypt mismatch")
	}
	fmt.Println(`========== TestEncAesCbc End ==========`)
}

/* TestBenchmark-EncAesCbcEncrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncAesCbcEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesCbcEncrypt Begin ==========`)
	in := "bench-kit-aes-cbc-data"
	key := encAESKey
	for b.Loop() {
		_, _ = morekit.EncAesCbcEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncAesCbcEncrypt End ==========`)
}

/* TestBenchmark-EncAesCbcDecrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncAesCbcDecrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesCbcDecrypt Begin ==========`)
	in := "bench-kit-aes-cbc-data"
	key := encAESKey
	ciphertext, _ := morekit.EncAesCbcEncrypt(in, key)
	for b.Loop() {
		_, _ = morekit.EncAesCbcDecrypt(ciphertext, key)
	}
	fmt.Println(`========== BenchmarkEncAesCbcDecrypt End ==========`)
}

/* TestUnit-EncDes by:Leftyer dt:2024-08-06 */
func TestEncDes(t *testing.T) {
	fmt.Println(`========== TestEncDes Begin ==========`)
	in := "hello,kit-des"
	key := encDESKey
	ciphertext, err := morekit.EncDesEncrypt(in, key)
	if err != nil {
		t.Fatalf("des encrypt err:%v", err)
	}
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Key:=>%s`+"\n", key)
	fmt.Printf(`CipherText:=>%s`+"\n", ciphertext)
	plaintext, err := morekit.EncDesDecrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("des decrypt err:%v", err)
	}
	fmt.Printf(`PlainText:=>%s`+"\n", plaintext)
	if plaintext != in {
		t.Fatal("des decrypt mismatch")
	}
	fmt.Println(`========== TestEncDes End ==========`)
}

/* TestBenchmark-EncDesEncrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncDesEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncDesEncrypt Begin ==========`)
	in := "bench-kit-des"
	key := encDESKey
	for b.Loop() {
		_, _ = morekit.EncDesEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncDesEncrypt End ==========`)
}

/* TestBenchmark-EncDesDecrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncDesDecrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncDesDecrypt Begin ==========`)
	in := "bench-kit-des"
	key := encDESKey
	ciphertext, _ := morekit.EncDesEncrypt(in, key)
	for b.Loop() {
		_, _ = morekit.EncDesDecrypt(ciphertext, key)
	}
	fmt.Println(`========== BenchmarkEncDesDecrypt End ==========`)
}

/* TestUnit-EncBase64 by:Leftyer dt:2024-08-06 */
func TestEncBase64(t *testing.T) {
	fmt.Println(`========== TestEncBase64 Begin ==========`)
	in := "hello,kit-base64"
	out := morekit.EncBase64Encode(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	decoded, err := morekit.EncBase64Decode(out)
	if err != nil {
		t.Fatalf("base64 decode err:%v", err)
	}
	fmt.Printf(`Decoded:=>%s`+"\n", decoded)
	if decoded != in {
		t.Fatal("base64 decode mismatch")
	}
	fmt.Println(`========== TestEncBase64 End ==========`)
}

/* TestBenchmark-EncBase64Encode by:Leftyer dt:2024-08-06 */
func BenchmarkEncBase64Encode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64Encode Begin ==========`)
	in := "bench-kit-base64-data"
	for b.Loop() {
		_ = morekit.EncBase64Encode(in)
	}
	fmt.Println(`========== BenchmarkEncBase64Encode End ==========`)
}

/* TestBenchmark-EncBase64Decode by:Leftyer dt:2024-08-06 */
func BenchmarkEncBase64Decode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64Decode Begin ==========`)
	in := "bench-kit-base64-data"
	encoded := morekit.EncBase64Encode(in)
	for b.Loop() {
		_, _ = morekit.EncBase64Decode(encoded)
	}
	fmt.Println(`========== BenchmarkEncBase64Decode End ==========`)
}

/* TestUnit-EncBase64URL by:Leftyer dt:2024-08-06 */
func TestEncBase64URL(t *testing.T) {
	fmt.Println(`========== TestEncBase64URL Begin ==========`)
	in := "hello,kit-base64-url/+="
	out := morekit.EncBase64URLEncode(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	decoded, err := morekit.EncBase64URLDecode(out)
	if err != nil {
		t.Fatalf("base64url decode err:%v", err)
	}
	fmt.Printf(`Decoded:=>%s`+"\n", decoded)
	if decoded != in {
		t.Fatal("base64url decode mismatch")
	}
	fmt.Println(`========== TestEncBase64URL End ==========`)
}

/* TestBenchmark-EncBase64URLEncode by:Leftyer dt:2024-08-06 */
func BenchmarkEncBase64URLEncode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64URLEncode Begin ==========`)
	in := "bench-kit-base64-url-data/+="
	for b.Loop() {
		_ = morekit.EncBase64URLEncode(in)
	}
	fmt.Println(`========== BenchmarkEncBase64URLEncode End ==========`)
}

/* TestBenchmark-EncBase64URLDecode by:Leftyer dt:2024-08-06 */
func BenchmarkEncBase64URLDecode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64URLDecode Begin ==========`)
	in := "bench-kit-base64-url-data/+="
	encoded := morekit.EncBase64URLEncode(in)
	for b.Loop() {
		_, _ = morekit.EncBase64URLDecode(encoded)
	}
	fmt.Println(`========== BenchmarkEncBase64URLDecode End ==========`)
}

/* TestUnit-EncRsa by:Leftyer dt:2024-08-06 */
func TestEncRsa(t *testing.T) {
	fmt.Println(`========== TestEncRsa Begin ==========`)
	priKey, pubKey, err := morekit.EncRsaGenerateKey(2048)
	if err != nil {
		t.Fatalf("rsa generate key err:%v", err)
	}
	in := "hello,kit-rsa"
	ciphertext, err := morekit.EncRsaEncrypt(in, pubKey)
	if err != nil {
		t.Fatalf("rsa encrypt err:%v", err)
	}
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`CipherText:=>%s`+"\n", ciphertext)
	plaintext, err := morekit.EncRsaDecrypt(ciphertext, priKey)
	if err != nil {
		t.Fatalf("rsa decrypt err:%v", err)
	}
	fmt.Printf(`PlainText:=>%s`+"\n", plaintext)
	if plaintext != in {
		t.Fatal("rsa decrypt mismatch")
	}
	sign, err := morekit.EncRsaSign(in, priKey)
	if err != nil {
		t.Fatalf("rsa sign err:%v", err)
	}
	fmt.Printf(`Sign:=>%s`+"\n", sign)
	if err := morekit.EncRsaVerify(in, sign, pubKey); err != nil {
		t.Fatalf("rsa verify err:%v", err)
	}
	fmt.Println(`========== TestEncRsa End ==========`)
}

/* TestBenchmark-EncRsaGenerateKey by:Leftyer dt:2024-08-06 */
func BenchmarkEncRsaGenerateKey(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaGenerateKey Begin ==========`)
	for b.Loop() {
		_, _, _ = morekit.EncRsaGenerateKey(2048)
	}
	fmt.Println(`========== BenchmarkEncRsaGenerateKey End ==========`)
}

/* TestBenchmark-EncRsaEncrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncRsaEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaEncrypt Begin ==========`)
	_, pubKey, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	for b.Loop() {
		_, _ = morekit.EncRsaEncrypt(in, pubKey)
	}
	fmt.Println(`========== BenchmarkEncRsaEncrypt End ==========`)
}

/* TestBenchmark-EncRsaDecrypt by:Leftyer dt:2024-08-06 */
func BenchmarkEncRsaDecrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaDecrypt Begin ==========`)
	priKey, pubKey, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	ciphertext, _ := morekit.EncRsaEncrypt(in, pubKey)
	for b.Loop() {
		_, _ = morekit.EncRsaDecrypt(ciphertext, priKey)
	}
	fmt.Println(`========== BenchmarkEncRsaDecrypt End ==========`)
}

/* TestBenchmark-EncRsaSign by:Leftyer dt:2024-08-06 */
func BenchmarkEncRsaSign(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaSign Begin ==========`)
	priKey, _, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	for b.Loop() {
		_, _ = morekit.EncRsaSign(in, priKey)
	}
	fmt.Println(`========== BenchmarkEncRsaSign End ==========`)
}

/* TestBenchmark-EncRsaVerify by:Leftyer dt:2024-08-06 */
func BenchmarkEncRsaVerify(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaVerify Begin ==========`)
	priKey, pubKey, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	sign, _ := morekit.EncRsaSign(in, priKey)
	for b.Loop() {
		_ = morekit.EncRsaVerify(in, sign, pubKey)
	}
	fmt.Println(`========== BenchmarkEncRsaVerify End ==========`)
}

/* TestUnit-EncUrl by:Leftyer dt:2024-08-06 */
func TestEncUrl(t *testing.T) {
	fmt.Println(`========== TestEncUrl Begin ==========`)
	in := "hello kit?name=左耳&age=18"
	out := morekit.EncUrlEncode(in)
	fmt.Printf(`Input:=>%s`+"\n", in)
	fmt.Printf(`Output:=>%s`+"\n", out)
	decoded, err := morekit.EncUrlDecode(out)
	if err != nil {
		t.Fatalf("url decode err:%v", err)
	}
	fmt.Printf(`Decoded:=>%s`+"\n", decoded)
	if decoded != in {
		t.Fatal("url decode mismatch")
	}
	fmt.Println(`========== TestEncUrl End ==========`)
}

/* TestBenchmark-EncUrlEncode by:Leftyer dt:2024-08-06 */
func BenchmarkEncUrlEncode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncUrlEncode Begin ==========`)
	in := "bench kit url encode?param=test&value=123"
	for b.Loop() {
		_ = morekit.EncUrlEncode(in)
	}
	fmt.Println(`========== BenchmarkEncUrlEncode End ==========`)
}

/* TestBenchmark-EncUrlDecode by:Leftyer dt:2024-08-06 */
func BenchmarkEncUrlDecode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncUrlDecode Begin ==========`)
	in := "bench kit url encode?param=test&value=123"
	encoded := morekit.EncUrlEncode(in)
	for b.Loop() {
		_, _ = morekit.EncUrlDecode(encoded)
	}
	fmt.Println(`========== BenchmarkEncUrlDecode End ==========`)
}

/* TestUnit-EncArgon2id by:Leftyer dt:2024-08-06 */
func TestEncArgon2id(t *testing.T) {
	fmt.Println(`========== TestEncArgon2id Begin ==========`)
	password := "my-secret-password"
	hash, err := morekit.EncArgon2idHash(password)
	if err != nil {
		t.Fatalf("argon2id hash err:%v", err)
	}
	fmt.Printf(`Password:=>%s`+"\n", password)
	fmt.Printf(`Hash:=>%s`+"\n", hash)
	ok, err := morekit.EncArgon2idVerify(password, hash)
	if err != nil {
		t.Fatalf("argon2id verify err:%v", err)
	}
	if !ok {
		t.Fatal("argon2id verify failed")
	}
	fmt.Println(`========== TestEncArgon2id End ==========`)
}

/* TestBenchmark-EncArgon2idHash by:Leftyer dt:2024-08-06 */
func BenchmarkEncArgon2idHash(b *testing.B) {
	fmt.Println(`========== BenchmarkEncArgon2idHash Begin ==========`)
	password := "bench-password"
	for b.Loop() {
		_, _ = morekit.EncArgon2idHash(password)
	}
	fmt.Println(`========== BenchmarkEncArgon2idHash End ==========`)
}

/* TestBenchmark-EncArgon2idVerify by:Leftyer dt:2024-08-06 */
func BenchmarkEncArgon2idVerify(b *testing.B) {
	fmt.Println(`========== BenchmarkEncArgon2idVerify Begin ==========`)
	password := "bench-password"
	hash, _ := morekit.EncArgon2idHash(password)
	for b.Loop() {
		_, _ = morekit.EncArgon2idVerify(password, hash)
	}
	fmt.Println(`========== BenchmarkEncArgon2idVerify End ==========`)
}

/* TestUnit-EncBcrypt by:Leftyer dt:2024-08-06 */
func TestEncBcrypt(t *testing.T) {
	fmt.Println(`========== TestEncBcrypt Begin ==========`)
	password := "my-bcrypt-password"
	hash, err := morekit.EncBcryptHash(password)
	if err != nil {
		t.Fatalf("bcrypt hash err:%v", err)
	}
	fmt.Printf(`Password:=>%s`+"\n", password)
	fmt.Printf(`Hash:=>%s`+"\n", hash)
	ok := morekit.EncBcryptVerify(password, hash)
	if !ok {
		t.Fatal("bcrypt verify failed")
	}
	fmt.Println(`========== TestEncBcrypt End ==========`)
}

/* TestBenchmark-EncBcryptHash by:Leftyer dt:2024-08-06 */
func BenchmarkEncBcryptHash(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBcryptHash Begin ==========`)
	password := "bench-bcrypt"
	for b.Loop() {
		_, _ = morekit.EncBcryptHash(password)
	}
	fmt.Println(`========== BenchmarkEncBcryptHash End ==========`)
}

/* TestBenchmark-EncBcryptVerify by:Leftyer dt:2024-08-06 */
func BenchmarkEncBcryptVerify(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBcryptVerify Begin ==========`)
	password := "bench-bcrypt"
	hash, _ := morekit.EncBcryptHash(password)
	for b.Loop() {
		_ = morekit.EncBcryptVerify(password, hash)
	}
	fmt.Println(`========== BenchmarkEncBcryptVerify End ==========`)
}

/*
 * TestEncBcryptLongPassword 超过 72 字节的口令也要能注册与校验
 * 旧实现直接把原文交给 bcrypt，24 个汉字以上就报英文原文错误，改密与建号被拦
 * by:Leftyer dt:2024-08-06
 */
func TestEncBcryptLongPassword(t *testing.T) {
	fmt.Println(`========== TestEncBcryptLongPassword Begin ==========`)
	long := strings.Repeat("长口令abc", 20)
	hash, err := morekit.EncBcryptHash(long)
	if err != nil {
		t.Fatalf("长口令哈希失败: %v", err)
	}
	if !morekit.EncBcryptVerify(long, hash) {
		t.Fatal("长口令校验应通过")
	}
	if morekit.EncBcryptVerify(long+"x", hash) {
		t.Fatal("错误口令不得通过")
	}
	/* 只保留前 80 字节的前缀也必须判否，证明没有被截断成前 72 字节 */
	if morekit.EncBcryptVerify(long[:80], hash) {
		t.Fatal("超长口令的前缀不得通过校验")
	}
	/* 72 字节边界仍然原样进 bcrypt，与历史哈希保持同一算法 */
	boundary := strings.Repeat("a", 72)
	bHash, err := morekit.EncBcryptHash(boundary)
	if err != nil || !morekit.EncBcryptVerify(boundary, bHash) {
		t.Fatalf("72 字节边界口令失败: %v", err)
	}
	fmt.Println(`========== TestEncBcryptLongPassword End ==========`)
}

/* TestEncArgon2idRejectsOversizedParams 超大内存参数的哈希串必须直接报错，不能真去申请几 GB by:Leftyer dt:2024-08-06 */
func TestEncArgon2idRejectsOversizedParams(t *testing.T) {
	fmt.Println(`========== TestEncArgon2idRejectsOversizedParams Begin ==========`)
	salt := base64.RawStdEncoding.EncodeToString(make([]byte, 16))
	huge := "$argon2id$v=19$m=4194304,t=3,p=4$" + salt + "$" + salt
	if _, err := morekit.EncArgon2idVerify("pwd", huge); err == nil {
		t.Fatal("超出上限的 argon2 参数必须报错")
	}
	hash, err := morekit.EncArgon2idHash("pwd")
	if err != nil {
		t.Fatalf("argon2id hash err:%v", err)
	}
	ok, err := morekit.EncArgon2idVerify("pwd", hash)
	if err != nil || !ok {
		t.Fatalf("正常哈希不得被上限误拦: ok=%v err=%v", ok, err)
	}
	fmt.Println(`========== TestEncArgon2idRejectsOversizedParams End ==========`)
}

/*
 * TestRsaDecryptAcceptsPKCS8 openssl genpkey 产出的 PKCS8 私钥也要能解
 * 本库自己产的是 PKCS1，只认 PKCS1 会让外部生成的密钥对直接不可用
 * by:Leftyer dt:2024-08-06
 */
func TestRsaDecryptAcceptsPKCS8(t *testing.T) {
	fmt.Println(`========== TestRsaDecryptAcceptsPKCS8 Begin ==========`)
	pri, pub, err := morekit.EncRsaGenerateKey(2048)
	if err != nil {
		t.Fatalf("生成密钥失败: %v", err)
	}
	block, _ := pem.Decode([]byte(pri))
	if block == nil {
		t.Fatal("PKCS1 私钥解析失败")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("解析 PKCS1 失败: %v", err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("转 PKCS8 失败: %v", err)
	}
	pkcs8Pem := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))

	cipherText, err := morekit.EncRsaEncrypt("pkcs8-payload", pub)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	plain, err := morekit.EncRsaDecrypt(cipherText, pkcs8Pem)
	if err != nil {
		t.Fatalf("PKCS8 私钥解密失败: %v", err)
	}
	if plain != "pkcs8-payload" {
		t.Fatalf("解密结果不符: %q", plain)
	}
	fmt.Println(`========== TestRsaDecryptAcceptsPKCS8 End ==========`)
}
