/* morekit_Encryption_test.go Test-define by:Leftyer dt:2025-11-01 */

package unitTest

import (
	"fmt"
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

/* TestUnit-EncMd5 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncMd5 by:Leftyer dt:2025-11-01 */
func BenchmarkEncMd5(b *testing.B) {
	fmt.Println(`========== BenchmarkEncMd5 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncMd5(in)
	}
	fmt.Println(`========== BenchmarkEncMd5 End ==========`)
}

/* TestUnit-EncSha1 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncSha1 by:Leftyer dt:2025-11-01 */
func BenchmarkEncSha1(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha1 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha1(in)
	}
	fmt.Println(`========== BenchmarkEncSha1 End ==========`)
}

/* TestUnit-EncSha256 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncSha256 by:Leftyer dt:2025-11-01 */
func BenchmarkEncSha256(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha256 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha256(in)
	}
	fmt.Println(`========== BenchmarkEncSha256 End ==========`)
}

/* TestUnit-EncSha512 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncSha512 by:Leftyer dt:2025-11-01 */
func BenchmarkEncSha512(b *testing.B) {
	fmt.Println(`========== BenchmarkEncSha512 Begin ==========`)
	in := encBenchKey
	for b.Loop() {
		_ = morekit.EncSha512(in)
	}
	fmt.Println(`========== BenchmarkEncSha512 End ==========`)
}

/* TestUnit-EncHmacSha256 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncHmacSha256 by:Leftyer dt:2025-11-01 */
func BenchmarkEncHmacSha256(b *testing.B) {
	fmt.Println(`========== BenchmarkEncHmacSha256 Begin ==========`)
	in := encBenchKey
	key := "bench-key"
	for b.Loop() {
		_ = morekit.EncHmacSha256(in, key)
	}
	fmt.Println(`========== BenchmarkEncHmacSha256 End ==========`)
}

/* TestUnit-EncHmacSha512 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncHmacSha512 by:Leftyer dt:2025-11-01 */
func BenchmarkEncHmacSha512(b *testing.B) {
	fmt.Println(`========== BenchmarkEncHmacSha512 Begin ==========`)
	in := encBenchKey
	key := "bench-key"
	for b.Loop() {
		_ = morekit.EncHmacSha512(in, key)
	}
	fmt.Println(`========== BenchmarkEncHmacSha512 End ==========`)
}

/* TestUnit-EncAesGcm by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncAesGcmEncrypt by:Leftyer dt:2025-11-01 */
func BenchmarkEncAesGcmEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesGcmEncrypt Begin ==========`)
	in := "bench-kit-aes-gcm-data"
	key := encAESKey
	for b.Loop() {
		_, _ = morekit.EncAesGcmEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncAesGcmEncrypt End ==========`)
}

/* TestBenchmark-EncAesGcmDecrypt by:Leftyer dt:2025-11-01 */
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

/* TestUnit-EncAesCbc by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncAesCbcEncrypt by:Leftyer dt:2025-11-01 */
func BenchmarkEncAesCbcEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncAesCbcEncrypt Begin ==========`)
	in := "bench-kit-aes-cbc-data"
	key := encAESKey
	for b.Loop() {
		_, _ = morekit.EncAesCbcEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncAesCbcEncrypt End ==========`)
}

/* TestBenchmark-EncAesCbcDecrypt by:Leftyer dt:2025-11-01 */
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

/* TestUnit-EncDes by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncDesEncrypt by:Leftyer dt:2025-11-01 */
func BenchmarkEncDesEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncDesEncrypt Begin ==========`)
	in := "bench-kit-des"
	key := encDESKey
	for b.Loop() {
		_, _ = morekit.EncDesEncrypt(in, key)
	}
	fmt.Println(`========== BenchmarkEncDesEncrypt End ==========`)
}

/* TestBenchmark-EncDesDecrypt by:Leftyer dt:2025-11-01 */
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

/* TestUnit-EncBase64 by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncBase64Encode by:Leftyer dt:2025-11-01 */
func BenchmarkEncBase64Encode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64Encode Begin ==========`)
	in := "bench-kit-base64-data"
	for b.Loop() {
		_ = morekit.EncBase64Encode(in)
	}
	fmt.Println(`========== BenchmarkEncBase64Encode End ==========`)
}

/* TestBenchmark-EncBase64Decode by:Leftyer dt:2025-11-01 */
func BenchmarkEncBase64Decode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64Decode Begin ==========`)
	in := "bench-kit-base64-data"
	encoded := morekit.EncBase64Encode(in)
	for b.Loop() {
		_, _ = morekit.EncBase64Decode(encoded)
	}
	fmt.Println(`========== BenchmarkEncBase64Decode End ==========`)
}

/* TestUnit-EncBase64URL by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncBase64URLEncode by:Leftyer dt:2025-11-01 */
func BenchmarkEncBase64URLEncode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64URLEncode Begin ==========`)
	in := "bench-kit-base64-url-data/+="
	for b.Loop() {
		_ = morekit.EncBase64URLEncode(in)
	}
	fmt.Println(`========== BenchmarkEncBase64URLEncode End ==========`)
}

/* TestBenchmark-EncBase64URLDecode by:Leftyer dt:2025-11-01 */
func BenchmarkEncBase64URLDecode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBase64URLDecode Begin ==========`)
	in := "bench-kit-base64-url-data/+="
	encoded := morekit.EncBase64URLEncode(in)
	for b.Loop() {
		_, _ = morekit.EncBase64URLDecode(encoded)
	}
	fmt.Println(`========== BenchmarkEncBase64URLDecode End ==========`)
}

/* TestUnit-EncRsa by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncRsaGenerateKey by:Leftyer dt:2025-11-01 */
func BenchmarkEncRsaGenerateKey(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaGenerateKey Begin ==========`)
	for b.Loop() {
		_, _, _ = morekit.EncRsaGenerateKey(2048)
	}
	fmt.Println(`========== BenchmarkEncRsaGenerateKey End ==========`)
}

/* TestBenchmark-EncRsaEncrypt by:Leftyer dt:2025-11-01 */
func BenchmarkEncRsaEncrypt(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaEncrypt Begin ==========`)
	_, pubKey, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	for b.Loop() {
		_, _ = morekit.EncRsaEncrypt(in, pubKey)
	}
	fmt.Println(`========== BenchmarkEncRsaEncrypt End ==========`)
}

/* TestBenchmark-EncRsaDecrypt by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncRsaSign by:Leftyer dt:2025-11-01 */
func BenchmarkEncRsaSign(b *testing.B) {
	fmt.Println(`========== BenchmarkEncRsaSign Begin ==========`)
	priKey, _, _ := morekit.EncRsaGenerateKey(2048)
	in := encRSABenchKey
	for b.Loop() {
		_, _ = morekit.EncRsaSign(in, priKey)
	}
	fmt.Println(`========== BenchmarkEncRsaSign End ==========`)
}

/* TestBenchmark-EncRsaVerify by:Leftyer dt:2025-11-01 */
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

/* TestUnit-EncUrl by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncUrlEncode by:Leftyer dt:2025-11-01 */
func BenchmarkEncUrlEncode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncUrlEncode Begin ==========`)
	in := "bench kit url encode?param=test&value=123"
	for b.Loop() {
		_ = morekit.EncUrlEncode(in)
	}
	fmt.Println(`========== BenchmarkEncUrlEncode End ==========`)
}

/* TestBenchmark-EncUrlDecode by:Leftyer dt:2025-11-01 */
func BenchmarkEncUrlDecode(b *testing.B) {
	fmt.Println(`========== BenchmarkEncUrlDecode Begin ==========`)
	in := "bench kit url encode?param=test&value=123"
	encoded := morekit.EncUrlEncode(in)
	for b.Loop() {
		_, _ = morekit.EncUrlDecode(encoded)
	}
	fmt.Println(`========== BenchmarkEncUrlDecode End ==========`)
}

/* TestUnit-EncArgon2id by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncArgon2idHash by:Leftyer dt:2025-11-01 */
func BenchmarkEncArgon2idHash(b *testing.B) {
	fmt.Println(`========== BenchmarkEncArgon2idHash Begin ==========`)
	password := "bench-password"
	for b.Loop() {
		_, _ = morekit.EncArgon2idHash(password)
	}
	fmt.Println(`========== BenchmarkEncArgon2idHash End ==========`)
}

/* TestBenchmark-EncArgon2idVerify by:Leftyer dt:2025-11-01 */
func BenchmarkEncArgon2idVerify(b *testing.B) {
	fmt.Println(`========== BenchmarkEncArgon2idVerify Begin ==========`)
	password := "bench-password"
	hash, _ := morekit.EncArgon2idHash(password)
	for b.Loop() {
		_, _ = morekit.EncArgon2idVerify(password, hash)
	}
	fmt.Println(`========== BenchmarkEncArgon2idVerify End ==========`)
}

/* TestUnit-EncBcrypt by:Leftyer dt:2025-11-01 */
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

/* TestBenchmark-EncBcryptHash by:Leftyer dt:2025-11-01 */
func BenchmarkEncBcryptHash(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBcryptHash Begin ==========`)
	password := "bench-bcrypt"
	for b.Loop() {
		_, _ = morekit.EncBcryptHash(password)
	}
	fmt.Println(`========== BenchmarkEncBcryptHash End ==========`)
}

/* TestBenchmark-EncBcryptVerify by:Leftyer dt:2025-11-01 */
func BenchmarkEncBcryptVerify(b *testing.B) {
	fmt.Println(`========== BenchmarkEncBcryptVerify Begin ==========`)
	password := "bench-bcrypt"
	hash, _ := morekit.EncBcryptHash(password)
	for b.Loop() {
		_ = morekit.EncBcryptVerify(password, hash)
	}
	fmt.Println(`========== BenchmarkEncBcryptVerify End ==========`)
}
