/*
 * kitEncryption.go Encryption-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitEncryption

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
	"io"
	"net/url"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

/* ENC-MD5 by:Leftyer dt:2025-11-01 */
/* 场景：文件校验、数据指纹、非安全场景缓存key；密码存储绝对不能用 */
func Md5Str(str string) string {
	if str == "" {
		return ""
	}
	h := md5.New()
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-SHA1 by:Leftyer dt:2025-11-01 */
/* 场景：Git commit ID、旧系统兼容、TLS/SSL证书指纹；密码存储绝对不能用 */
func Sha1Str(str string) string {
	if str == "" {
		return ""
	}
	h := sha1.New()
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-SHA256 by:Leftyer dt:2025-11-01 */
/* 场景：API签名、数据完整性校验、证书指纹、区块链；密码存储绝对不能用 */
func Sha256Str(str string) string {
	if str == "" {
		return ""
	}
	h := sha256.New()
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-SHA512 by:Leftyer dt:2025-11-01 */
/* 场景：高安全签名、TLS 1.3、长数据校验；密码存储绝对不能用 */
func Sha512Str(str string) string {
	if str == "" {
		return ""
	}
	h := sha512.New()
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-HMAC-SHA256 by:Leftyer dt:2025-11-01 */
/* 场景：API请求签名、JWT签名、Webhook验签、防篡改 */
func HmacSha256Str(str, key string) string {
	if str == "" || key == "" {
		return ""
	}
	h := hmac.New(sha256.New, []byte(key))
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-HMAC-SHA512 by:Leftyer dt:2025-11-01 */
/* 场景：高安全API签名、金融交易验签 */
func HmacSha512Str(str, key string) string {
	if str == "" || key == "" {
		return ""
	}
	h := hmac.New(sha512.New, []byte(key))
	if _, err := h.Write([]byte(str)); err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

/* ENC-AES-GCM-Encrypt by:Leftyer dt:2025-11-01 */
/* 场景：数据库字段加密、配置文件加密、通信数据加密；推荐首选 */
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

/* ENC-AES-GCM-Decrypt by:Leftyer dt:2025-11-01 */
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

/* ENC-AES-CBC-Encrypt by:Leftyer dt:2025-11-01 */
/* 场景：兼容旧系统、第三方对接；GCM不可用时备选 */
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

/* ENC-AES-CBC-Decrypt by:Leftyer dt:2025-11-01 */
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

/* ENC-DES-Encrypt by:Leftyer dt:2025-11-01 */
/* 场景：遗留系统兼容 ONLY；DES已破解，生产环境禁用 */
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

/* ENC-DES-Decrypt by:Leftyer dt:2025-11-01 */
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

/* ENC-Base64-Encode by:Leftyer dt:2025-11-01 */
/* 场景：二进制数据文本化、URL参数编码、配置文件存储 */
func Base64Encode(str string) string {
	if str == "" {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte(str))
}

/* ENC-Base64-Decode by:Leftyer dt:2025-11-01 */
func Base64Decode(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	data, err := base64.StdEncoding.DecodeString(str)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

/* ENC-Base64-URL-Encode by:Leftyer dt:2025-11-01 */
/* 场景：JWT、URL路径参数、文件名编码（无+/=） */
func Base64URLEncode(str string) string {
	if str == "" {
		return ""
	}
	return base64.URLEncoding.EncodeToString([]byte(str))
}

/* ENC-Base64-URL-Decode by:Leftyer dt:2025-11-01 */
func Base64URLDecode(str string) (string, error) {
	if str == "" {
		return "", nil
	}
	data, err := base64.URLEncoding.DecodeString(str)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

/* ENC-RSA-GenerateKey by:Leftyer dt:2025-11-01 */
/* 场景：数字签名、密钥交换、证书体系 */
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

/* ENC-RSA-Encrypt by:Leftyer dt:2025-11-01 */
/* 场景：加密对称密钥、短数据加密（OAEP比PKCS1v15安全） */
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

/* ENC-RSA-Decrypt by:Leftyer dt:2025-11-01 */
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

/* ENC-RSA-Sign by:Leftyer dt:2025-11-01 */
/* 场景：软件签名、API请求签名、证书签发 */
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

/* ENC-RSA-Verify by:Leftyer dt:2025-11-01 */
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

/* ENC-URL-Encode by:Leftyer dt:2025-11-01 */
/* 场景：HTTP URL参数编码、表单数据编码 */
func UrlEncode(str string) string {
	return url.QueryEscape(str)
}

/* ENC-URL-Decode by:Leftyer dt:2025-11-01 */
func UrlDecode(str string) (string, error) {
	return url.QueryUnescape(str)
}

/*##################################### 密码哈希 Begin #####################################*/

/* ENC-Argon2id-Hash by:Leftyer dt:2025-11-01 */
/* 场景：登录密码存储（OWASP 2024首选推荐）
 * 参数：m=65536(64MB), t=3, p=4
 * 特性：内存硬、GPU/ASIC resistant、自包含参数+盐值 */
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

/* ENC-Argon2id-Verify by:Leftyer dt:2025-11-01 */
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

/* ENC-Bcrypt-Hash by:Leftyer dt:2025-11-01 */
/* 场景：登录密码存储（bcrypt已用系统兼容）
 * 参数：cost=12（约250ms）
 * 注意：密码超72字节会被截断，长密码需先SHA256 */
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

/* ENC-Bcrypt-Verify by:Leftyer dt:2025-11-01 */
func BcryptVerify(password, hash string) bool {
	if password == "" || hash == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

/*##################################### 密码哈希 End #####################################*/
