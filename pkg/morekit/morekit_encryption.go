/** morekit_encryption.go 加解密、签名与口令哈希门面 */

package morekit

import (
	"github.com/Leftyer/more-kit/internal/kitencryption"
)

/**---------------  加密与摘要 --------------- */

/** Encryption-Md5 */
func EncMd5(plaintext string) string {
	return kitencryption.Md5Str(plaintext)
}

/** Encryption-Sha1 */
func EncSha1(plaintext string) string {
	return kitencryption.Sha1Str(plaintext)
}

/** Encryption-Sha256 */
func EncSha256(plaintext string) string {
	return kitencryption.Sha256Str(plaintext)
}

/** Encryption-Sha512 */
func EncSha512(plaintext string) string {
	return kitencryption.Sha512Str(plaintext)
}

/** Encryption-HmacSha256 */
func EncHmacSha256(plaintext, key string) string {
	return kitencryption.HmacSha256Str(plaintext, key)
}

/** Encryption-HmacSha512 */
func EncHmacSha512(plaintext, key string) string {
	return kitencryption.HmacSha512Str(plaintext, key)
}

/** Encryption-AesGcmEncrypt */
func EncAesGcmEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesGcmEncrypt(plaintext, key)
}

/** Encryption-AesGcmDecrypt */
func EncAesGcmDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesGcmDecrypt(ciphertext, key)
}

/** 历史全生态常量：仅供宿主 domains.GlobalId 在迁移期引用，等价于 kitencryption.LegacyKey */
const LegacyGlobalId = kitencryption.LegacyKey

/** Encryption-AesCbcEncrypt */
func EncAesCbcEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesCbcEncrypt(plaintext, key)
}

/** Encryption-AesCbcDecrypt */
func EncAesCbcDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesCbcDecrypt(ciphertext, key)
}

/** Encryption-DesEncrypt */
func EncDesEncrypt(plaintext, key string) (string, error) {
	return kitencryption.DesEncrypt(plaintext, key)
}

/** Encryption-DesDecrypt */
func EncDesDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.DesDecrypt(ciphertext, key)
}

/** Encryption-Base64Encode */
func EncBase64Encode(plaintext string) string {
	return kitencryption.Base64Encode(plaintext)
}

/** Encryption-Base64Decode */
func EncBase64Decode(ciphertext string) (string, error) {
	return kitencryption.Base64Decode(ciphertext)
}

/** Encryption-Base64UrlEncode */
func EncBase64URLEncode(plaintext string) string {
	return kitencryption.Base64URLEncode(plaintext)
}

/** Encryption-Base64UrlDecode */
func EncBase64URLDecode(ciphertext string) (string, error) {
	return kitencryption.Base64URLDecode(ciphertext)
}

/** Encryption-RsaGenerateKey */
func EncRsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	return kitencryption.RsaGenerateKey(bits)
}

/** Encryption-RsaEncrypt */
func EncRsaEncrypt(plaintext, pubKey string) (string, error) {
	return kitencryption.RsaEncrypt(plaintext, pubKey)
}

/** Encryption-RsaDecrypt */
func EncRsaDecrypt(ciphertext, priKey string) (string, error) {
	return kitencryption.RsaDecrypt(ciphertext, priKey)
}

/** Encryption-RsaSign */
func EncRsaSign(data, priKey string) (string, error) {
	return kitencryption.RsaSign(data, priKey)
}

/** Encryption-RsaVerify */
func EncRsaVerify(data, sign, pubKey string) error {
	return kitencryption.RsaVerify(data, sign, pubKey)
}

/** Encryption-UrlEncode */
func EncUrlEncode(plaintext string) string {
	return kitencryption.UrlEncode(plaintext)
}

/** Encryption-UrlDecode */
func EncUrlDecode(ciphertext string) (string, error) {
	return kitencryption.UrlDecode(ciphertext)
}

/** Encryption-Argon2idHash */
func EncArgon2idHash(password string) (string, error) {
	return kitencryption.Argon2idHash(password)
}

/** Encryption-Argon2idVerify */
func EncArgon2idVerify(password, encodedHash string) (bool, error) {
	return kitencryption.Argon2idVerify(password, encodedHash)
}

/** Encryption-BcryptHash */
func EncBcryptHash(password string) (string, error) {
	return kitencryption.BcryptHash(password)
}

/** Encryption-BcryptVerify */
func EncBcryptVerify(password, hash string) bool {
	return kitencryption.BcryptVerify(password, hash)
}
