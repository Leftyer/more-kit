/** morekit_encryption.go 加解密、签名与口令哈希门面 by:Leftyer dt:2024-08-06 */

package morekit

import (
	"github.com/Leftyer/more-kit/internal/kitencryption"
)

/**---------------  加密与摘要 --------------- by:Leftyer dt:2024-08-06 */

/** Encryption-Md5 by:Leftyer dt:2024-08-06 */
func EncMd5(plaintext string) string {
	return kitencryption.Md5Str(plaintext)
}

/** Encryption-Sha1 by:Leftyer dt:2024-08-06 */
func EncSha1(plaintext string) string {
	return kitencryption.Sha1Str(plaintext)
}

/** Encryption-Sha256 by:Leftyer dt:2024-08-06 */
func EncSha256(plaintext string) string {
	return kitencryption.Sha256Str(plaintext)
}

/** Encryption-Sha512 by:Leftyer dt:2024-08-06 */
func EncSha512(plaintext string) string {
	return kitencryption.Sha512Str(plaintext)
}

/** Encryption-HmacSha256 by:Leftyer dt:2024-08-06 */
func EncHmacSha256(plaintext, key string) string {
	return kitencryption.HmacSha256Str(plaintext, key)
}

/** Encryption-HmacSha512 by:Leftyer dt:2024-08-06 */
func EncHmacSha512(plaintext, key string) string {
	return kitencryption.HmacSha512Str(plaintext, key)
}

/** Encryption-AesGcmEncrypt by:Leftyer dt:2024-08-06 */
func EncAesGcmEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesGcmEncrypt(plaintext, key)
}

/** Encryption-AesGcmDecrypt by:Leftyer dt:2024-08-06 */
func EncAesGcmDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesGcmDecrypt(ciphertext, key)
}

/** 历史全生态常量：仅供宿主 domains.GlobalId 在迁移期引用，等价于 kitencryption.LegacyKey by:Leftyer dt:2026-12-20 */
const LegacyGlobalId = kitencryption.LegacyKey

/** 机器绑定主密钥的 hex 形式，需要显式指定主密钥的调用方使用 by:Leftyer dt:2026-12-20 */
func EncMachineKeyHex() (string, error) {
	return kitencryption.MachineKeyHex()
}

/** Encryption-AesCbcEncrypt by:Leftyer dt:2024-08-06 */
func EncAesCbcEncrypt(plaintext, key string) (string, error) {
	return kitencryption.AesCbcEncrypt(plaintext, key)
}

/** Encryption-AesCbcDecrypt by:Leftyer dt:2024-08-06 */
func EncAesCbcDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.AesCbcDecrypt(ciphertext, key)
}

/** Encryption-DesEncrypt by:Leftyer dt:2024-08-06 */
func EncDesEncrypt(plaintext, key string) (string, error) {
	return kitencryption.DesEncrypt(plaintext, key)
}

/** Encryption-DesDecrypt by:Leftyer dt:2024-08-06 */
func EncDesDecrypt(ciphertext, key string) (string, error) {
	return kitencryption.DesDecrypt(ciphertext, key)
}

/** Encryption-Base64Encode by:Leftyer dt:2024-08-06 */
func EncBase64Encode(plaintext string) string {
	return kitencryption.Base64Encode(plaintext)
}

/** Encryption-Base64Decode by:Leftyer dt:2024-08-06 */
func EncBase64Decode(ciphertext string) (string, error) {
	return kitencryption.Base64Decode(ciphertext)
}

/** Encryption-Base64UrlEncode by:Leftyer dt:2024-08-06 */
func EncBase64URLEncode(plaintext string) string {
	return kitencryption.Base64URLEncode(plaintext)
}

/** Encryption-Base64UrlDecode by:Leftyer dt:2024-08-06 */
func EncBase64URLDecode(ciphertext string) (string, error) {
	return kitencryption.Base64URLDecode(ciphertext)
}

/** Encryption-RsaGenerateKey by:Leftyer dt:2024-08-06 */
func EncRsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	return kitencryption.RsaGenerateKey(bits)
}

/** Encryption-RsaEncrypt by:Leftyer dt:2024-08-06 */
func EncRsaEncrypt(plaintext, pubKey string) (string, error) {
	return kitencryption.RsaEncrypt(plaintext, pubKey)
}

/** Encryption-RsaDecrypt by:Leftyer dt:2024-08-06 */
func EncRsaDecrypt(ciphertext, priKey string) (string, error) {
	return kitencryption.RsaDecrypt(ciphertext, priKey)
}

/** Encryption-RsaSign by:Leftyer dt:2024-08-06 */
func EncRsaSign(data, priKey string) (string, error) {
	return kitencryption.RsaSign(data, priKey)
}

/** Encryption-RsaVerify by:Leftyer dt:2024-08-06 */
func EncRsaVerify(data, sign, pubKey string) error {
	return kitencryption.RsaVerify(data, sign, pubKey)
}

/** Encryption-UrlEncode by:Leftyer dt:2024-08-06 */
func EncUrlEncode(plaintext string) string {
	return kitencryption.UrlEncode(plaintext)
}

/** Encryption-UrlDecode by:Leftyer dt:2024-08-06 */
func EncUrlDecode(ciphertext string) (string, error) {
	return kitencryption.UrlDecode(ciphertext)
}

/** Encryption-Argon2idHash by:Leftyer dt:2024-08-06 */
func EncArgon2idHash(password string) (string, error) {
	return kitencryption.Argon2idHash(password)
}

/** Encryption-Argon2idVerify by:Leftyer dt:2024-08-06 */
func EncArgon2idVerify(password, encodedHash string) (bool, error) {
	return kitencryption.Argon2idVerify(password, encodedHash)
}

/** Encryption-BcryptHash by:Leftyer dt:2024-08-06 */
func EncBcryptHash(password string) (string, error) {
	return kitencryption.BcryptHash(password)
}

/** Encryption-BcryptVerify by:Leftyer dt:2024-08-06 */
func EncBcryptVerify(password, hash string) bool {
	return kitencryption.BcryptVerify(password, hash)
}
