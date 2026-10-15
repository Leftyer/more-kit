/*
 * kitencryption.go Encryption-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitencryption

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/url"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

/* Compute MD5 hex digest; use for file checksum / cache key only, NEVER for password storage by:Leftyer dt:2025-11-01 */
func Md5Str(str string) string {
	if str == "" {
		return ""
	}
	sum := md5.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Compute SHA1 hex digest; use for Git commit IDs / legacy compat / cert fingerprints, NEVER for password storage by:Leftyer dt:2025-11-01 */
func Sha1Str(str string) string {
	if str == "" {
		return ""
	}
	sum := sha1.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Compute SHA256 hex digest; use for API signing / integrity check / cert fingerprints / blockchain, NEVER for password storage by:Leftyer dt:2025-11-01 */
func Sha256Str(str string) string {
	if str == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Compute SHA512 hex digest; use for high-security signing / TLS1.3 / long-data checksum, NEVER for password storage by:Leftyer dt:2025-11-01 */
func Sha512Str(str string) string {
	if str == "" {
		return ""
	}
	sum := sha512.Sum512([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* HMAC-SHA256; use for API request signing / JWT / Webhook verification / tamper-proofing by:Leftyer dt:2025-11-01 */
func HmacSha256Str(str, key string) string {
	return hmacHex(sha256.New, str, key)
}

/* HMAC-SHA512; use for high-security API signing / financial transaction verification by:Leftyer dt:2025-11-01 */
func HmacSha512Str(str, key string) string {
	return hmacHex(sha512.New, str, key)
}

/* hmacHex: compute HMAC with given hash func and return hex-encoded digest by:Leftyer dt:2026-09-21 */
func hmacHex(newHash func() hash.Hash, str, key string) string {
	if str == "" || key == "" {
		return ""
	}
	mac := hmac.New(newHash, []byte(key))
	mac.Write([]byte(str))
	return hex.EncodeToString(mac.Sum(nil))
}

/* AES-GCM encrypt; preferred for DB fields / config files / transport payloads by:Leftyer dt:2025-11-01 */
func AesGcmEncrypt(plainText, key string) (string, error) {
	if plainText == "" || key == "" {
		return "", errors.New("empty input")
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	cipherText := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

/* AES-GCM decrypt by:Leftyer dt:2025-11-01 */
func AesGcmDecrypt(cipherText, key string) (string, error) {
	if cipherText == "" || key == "" {
		return "", errors.New("empty input")
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("cipherText too short")
	}
	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plainText, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}
	return string(plainText), nil
}

/* AES-CBC encrypt; legacy/3rd-party compat only, fallback when GCM is unavailable by:Leftyer dt:2025-11-01 */
func AesCbcEncrypt(plainText, key string) (string, error) {
	if plainText == "" || key == "" {
		return "", errors.New("empty input")
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	plainBytes := []byte(plainText)
	padding := block.BlockSize() - len(plainBytes)%block.BlockSize()
	padText := append(plainBytes, bytes.Repeat([]byte{byte(padding)}, padding)...)
	iv := make([]byte, block.BlockSize())
	if _, err = io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(padText, padText)
	return base64.StdEncoding.EncodeToString(append(iv, padText...)), nil
}

/* AES-CBC decrypt by:Leftyer dt:2025-11-01 */
func AesCbcDecrypt(cipherText, key string) (string, error) {
	if cipherText == "" || key == "" {
		return "", errors.New("empty input")
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	blockSize := block.BlockSize()
	if len(data) < blockSize {
		return "", errors.New("cipherText too short")
	}
	iv, cipherData := data[:blockSize], data[blockSize:]
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherData, cipherData)
	padding := int(cipherData[len(cipherData)-1])
	return string(cipherData[:len(cipherData)-padding]), nil
}

/* DES encrypt; LEGACY SYSTEMS ONLY. DES is broken, do NOT use in production by:Leftyer dt:2025-11-01 */
func DesEncrypt(plainText, key string) (string, error) {
	if plainText == "" || key == "" {
		return "", errors.New("empty input")
	}
	block, err := des.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	plainBytes := []byte(plainText)
	padding := block.BlockSize() - len(plainBytes)%block.BlockSize()
	padText := append(plainBytes, bytes.Repeat([]byte{byte(padding)}, padding)...)
	iv := make([]byte, block.BlockSize())
	if _, err = io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(padText, padText)
	return base64.StdEncoding.EncodeToString(append(iv, padText...)), nil
}

/* DES decrypt by:Leftyer dt:2025-11-01 */
func DesDecrypt(cipherText, key string) (string, error) {
	if cipherText == "" || key == "" {
		return "", errors.New("empty input")
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	block, err := des.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	blockSize := block.BlockSize()
	if len(data) < blockSize {
		return "", errors.New("cipherText too short")
	}
	iv, cipherData := data[:blockSize], data[blockSize:]
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherData, cipherData)
	padding := int(cipherData[len(cipherData)-1])
	return string(cipherData[:len(cipherData)-padding]), nil
}

/* Std Base64 encode; binary-to-text / URL param / config file storage by:Leftyer dt:2025-11-01 */
func Base64Encode(str string) string {
	if str == "" {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(str))
}

/* Std Base64 decode by:Leftyer dt:2025-11-01 */
func Base64Decode(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	data, err := base64.StdEncoding.DecodeString(str)
	return string(data), err
}

/* Base64URL encode; JWT / URL path params / filename-safe (no +/=) by:Leftyer dt:2025-11-01 */
func Base64URLEncode(str string) string {
	if str == "" {
		return ""
	}
	return base64.URLEncoding.EncodeToString([]byte(str))
}

/* Base64URL decode by:Leftyer dt:2025-11-01 */
func Base64URLDecode(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	data, err := base64.URLEncoding.DecodeString(str)
	return string(data), err
}

/* Generate RSA key pair (PEM); use for digital signatures / key exchange / PKI by:Leftyer dt:2025-11-01 */
func RsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	if bits <= 0 {
		bits = 2048
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return "", "", err
	}
	priBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	priBlock := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: priBytes}
	priKey = string(pem.EncodeToMemory(priBlock))
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubBlock := &pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}
	pubKey = string(pem.EncodeToMemory(pubBlock))
	return priKey, pubKey, nil
}

/* RSA-OAEP encrypt (SHA256); encrypt symmetric keys / short payloads by:Leftyer dt:2025-11-01 */
func RsaEncrypt(plainText, pubKey string) (string, error) {
	if plainText == "" || pubKey == "" {
		return "", errors.New("empty input")
	}
	block, _ := pem.Decode([]byte(pubKey))
	if block == nil {
		return "", errors.New("invalid public key")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}
	pub := pubInterface.(*rsa.PublicKey)
	cipherData, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, []byte(plainText), nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(cipherData), nil
}

/* RSA-OAEP decrypt (SHA256) by:Leftyer dt:2025-11-01 */
func RsaDecrypt(cipherText, priKey string) (string, error) {
	if cipherText == "" || priKey == "" {
		return "", errors.New("empty input")
	}
	block, _ := pem.Decode([]byte(priKey))
	if block == nil {
		return "", errors.New("invalid private key")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	plainData, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, data, nil)
	if err != nil {
		return "", err
	}
	return string(plainData), nil
}

/* RSA-PKCS1v15 sign (SHA256); software signing / API auth / cert issuance by:Leftyer dt:2025-11-01 */
func RsaSign(data, priKey string) (string, error) {
	if data == "" || priKey == "" {
		return "", errors.New("empty input")
	}
	block, _ := pem.Decode([]byte(priKey))
	if block == nil {
		return "", errors.New("invalid private key")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte(data))
	signData, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signData), nil
}

/* RSA-PKCS1v15 verify (SHA256) by:Leftyer dt:2025-11-01 */
func RsaVerify(data, sign, pubKey string) error {
	if data == "" || sign == "" || pubKey == "" {
		return errors.New("empty input")
	}
	block, _ := pem.Decode([]byte(pubKey))
	if block == nil {
		return errors.New("invalid public key")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	pub := pubInterface.(*rsa.PublicKey)
	h := sha256.New()
	h.Write([]byte(data))
	signData, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return err
	}
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, h.Sum(nil), signData)
}

/* URL-encode; HTTP query string / form data encoding by:Leftyer dt:2025-11-01 */
func UrlEncode(str string) string {
	return url.QueryEscape(str)
}

/* URL-decode by:Leftyer dt:2025-11-01 */
func UrlDecode(str string) (string, error) {
	return url.QueryUnescape(str)
}

/*##################################### Password Hash Begin #####################################*/

/* Argon2id hash; OWASP 2024 recommended for login passwords. m=64MB,t=3,p=4, self-contained salt+params by:Leftyer dt:2025-11-01 */
func Argon2idHash(password string) (string, error) {
	if password == "" {
		return "", errors.New("empty password")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=4$%s$%s", b64Salt, b64Hash), nil
}

/* Argon2id verify by:Leftyer dt:2025-11-01 */
func Argon2idVerify(password, encodedHash string) (bool, error) {
	if password == "" || encodedHash == "" {
		return false, errors.New("empty input")
	}
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, errors.New("invalid hash format")
	}
	var memory, time uint32
	var parallelism uint8
	_, _ = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &parallelism)
	salt, _ := base64.RawStdEncoding.DecodeString(parts[4])
	hash, _ := base64.RawStdEncoding.DecodeString(parts[5])
	computedHash := argon2.IDKey([]byte(password), salt, time, memory, parallelism, uint32(len(hash)))
	if subtle.ConstantTimeCompare(hash, computedHash) == 1 {
		return true, nil
	}
	return false, nil
}

/* Bcrypt hash; login password storage (legacy-compatible). cost=12 (~250ms). Truncates >72B, pre-hash with SHA256 for long pwd by:Leftyer dt:2025-11-01 */
func BcryptHash(password string) (string, error) {
	if password == "" {
		return "", errors.New("empty password")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

/* Bcrypt verify by:Leftyer dt:2025-11-01 */
func BcryptVerify(password, hash string) bool {
	if password == "" || hash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

/*##################################### Password Hash End #####################################*/
