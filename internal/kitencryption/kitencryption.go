/* kitencryption.go 摘要 / 对称加解密 / 非对称签名 / 口令哈希 by:Leftyer dt:2024-08-06 */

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

/* 空入参与密文过短的统一错误文案，避免 11 处重复字面量 */
var (
	errEmptyInput     = errors.New(`empty input`)
	errCipherTooShort = errors.New(`cipherText too short`)
	/* 非整块密文会让 CryptBlocks panic，必须在调用前拦住 */
	errCipherMisaligned = errors.New(`cipherText not block aligned`)
)

/* Md5Str 计算 MD5 十六进制摘要，只用于文件校验和缓存键，严禁用于口令存储 by:Leftyer dt:2024-08-06 */
func Md5Str(str string) string {
	if str == `` {
		return ``
	}
	sum := md5.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Sha1Str SHA1 摘要，仅用于类 Git 短标识与老系统兼容，严禁用于口令 by:Leftyer dt:2024-08-06 */
func Sha1Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha1.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Sha256Str SHA256 摘要，用于接口签名、完整性校验与指纹，严禁用于口令 by:Leftyer dt:2024-08-06 */
func Sha256Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha256.Sum256([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* Sha512Str SHA512 摘要，用于签名、TLS1.3 与长校验和，严禁用于口令 by:Leftyer dt:2024-08-06 */
func Sha512Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha512.Sum512([]byte(str))
	return hex.EncodeToString(sum[:])
}

/* HmacSha256Str HMAC-SHA256，用于接口签名、JWT、回调校验与防篡改 by:Leftyer dt:2024-08-06 */
func HmacSha256Str(str, key string) string {
	return hmacHex(sha256.New, str, key)
}

/* HmacSha512Str HMAC-SHA512，用于高安全接口签名与交易验签 by:Leftyer dt:2024-08-06 */
func HmacSha512Str(str, key string) string {
	return hmacHex(sha512.New, str, key)
}

/* hmacHex 按传入哈希函数算 HMAC 并返回十六进制摘要 by:Leftyer dt:2024-08-06 */
func hmacHex(newHash func() hash.Hash, str, key string) string {
	if str == `` || key == `` {
		return ``
	}
	mac := hmac.New(newHash, []byte(key))
	mac.Write([]byte(str))
	return hex.EncodeToString(mac.Sum(nil))
}

/* AesGcmEncrypt AES-GCM 加密，库内首选：库字段、配置文件、传输载荷 by:Leftyer dt:2024-08-06 */
func AesGcmEncrypt(plainText, key string) (string, error) {
	if plainText == `` || key == `` {
		return ``, errEmptyInput
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return ``, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return ``, err
	}
	cipherText := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

/* AesGcmDecrypt AES-GCM 解密 by:Leftyer dt:2024-08-06 */
func AesGcmDecrypt(cipherText, key string) (string, error) {
	if cipherText == `` || key == `` {
		return ``, errEmptyInput
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return ``, err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return ``, err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return ``, errCipherTooShort
	}
	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plainText, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return ``, err
	}
	return string(plainText), nil
}

/* AesCbcEncrypt AES-CBC 加密，仅用于老系统与第三方兼容，GCM 不可用时兜底 by:Leftyer dt:2024-08-06 */
func AesCbcEncrypt(plainText, key string) (string, error) {
	if plainText == `` || key == `` {
		return ``, errEmptyInput
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	plainBytes := []byte(plainText)
	padding := block.BlockSize() - len(plainBytes)%block.BlockSize()
	padText := make([]byte, 0, len(plainBytes)+padding)
	padText = append(padText, plainBytes...)
	padText = append(padText, bytes.Repeat([]byte{byte(padding)}, padding)...)
	iv := make([]byte, block.BlockSize())
	if _, err = io.ReadFull(rand.Reader, iv); err != nil {
		return ``, err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(padText, padText)
	return base64.StdEncoding.EncodeToString(append(iv, padText...)), nil
}

/* AesCbcDecrypt AES-CBC 解密 by:Leftyer dt:2024-08-06 */
func AesCbcDecrypt(cipherText, key string) (string, error) {
	if cipherText == `` || key == `` {
		return ``, errEmptyInput
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return ``, err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	blockSize := block.BlockSize()
	if len(data) < blockSize {
		return ``, errCipherTooShort
	}
	if (len(data)-blockSize)%blockSize != 0 {
		return ``, errCipherMisaligned
	}
	iv, cipherData := data[:blockSize], data[blockSize:]
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherData, cipherData)
	plain, err := stripPKCS7(cipherData, blockSize)
	if err != nil {
		return ``, err
	}
	return string(plain), nil
}

/* stripPKCS7 校验并移除 PKCS7 填充；密文为空、padding 越界或填充字节不等时返回错误，避免切片 panic 与坏填充被接受 by:Leftyer dt:2024-08-06 */
func stripPKCS7(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New(`invalid CBC padding`)
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, errors.New(`invalid CBC padding`)
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, errors.New(`invalid CBC padding`)
		}
	}
	return data[:len(data)-padding], nil
}

/* DesEncrypt DES 加密，仅限对接老系统；DES 已被攻破，生产禁用 by:Leftyer dt:2024-08-06 */
func DesEncrypt(plainText, key string) (string, error) {
	if plainText == `` || key == `` {
		return ``, errEmptyInput
	}
	block, err := des.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	plainBytes := []byte(plainText)
	padding := block.BlockSize() - len(plainBytes)%block.BlockSize()
	padText := make([]byte, 0, len(plainBytes)+padding)
	padText = append(padText, plainBytes...)
	padText = append(padText, bytes.Repeat([]byte{byte(padding)}, padding)...)
	iv := make([]byte, block.BlockSize())
	if _, err = io.ReadFull(rand.Reader, iv); err != nil {
		return ``, err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(padText, padText)
	return base64.StdEncoding.EncodeToString(append(iv, padText...)), nil
}

/* DesDecrypt DES 解密 by:Leftyer dt:2024-08-06 */
func DesDecrypt(cipherText, key string) (string, error) {
	if cipherText == `` || key == `` {
		return ``, errEmptyInput
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return ``, err
	}
	block, err := des.NewCipher([]byte(key))
	if err != nil {
		return ``, err
	}
	blockSize := block.BlockSize()
	if len(data) < blockSize {
		return ``, errCipherTooShort
	}
	if (len(data)-blockSize)%blockSize != 0 {
		return ``, errCipherMisaligned
	}
	iv, cipherData := data[:blockSize], data[blockSize:]
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(cipherData, cipherData)
	plain, err := stripPKCS7(cipherData, blockSize)
	if err != nil {
		return ``, err
	}
	return string(plain), nil
}

/* Base64Encode 标准 Base64 编码，用于二进制转文本、URL 参数与配置文件存储 by:Leftyer dt:2024-08-06 */
func Base64Encode(str string) string {
	if str == `` {
		return ``
	}
	return base64.StdEncoding.EncodeToString([]byte(str))
}

/* Base64Decode 标准 Base64 解码 by:Leftyer dt:2024-08-06 */
func Base64Decode(str string) (string, error) {
	if str == `` {
		return ``, nil
	}
	data, err := base64.StdEncoding.DecodeString(str)
	return string(data), err
}

/* Base64URLEncode URL 安全 Base64 编码，不含 +/ 但保留 = 补位（需完全无补位请用 RawURLEncoding） by:Leftyer dt:2024-08-06 */
func Base64URLEncode(str string) string {
	if str == `` {
		return ``
	}
	return base64.URLEncoding.EncodeToString([]byte(str))
}

/* Base64URLDecode URL 安全 Base64 解码 by:Leftyer dt:2024-08-06 */
func Base64URLDecode(str string) (string, error) {
	if str == `` {
		return ``, nil
	}
	data, err := base64.URLEncoding.DecodeString(str)
	return string(data), err
}

/* RsaGenerateKey 生成 RSA 密钥对（PEM），用于数字签名、密钥交换与 PKI by:Leftyer dt:2024-08-06 */
func RsaGenerateKey(bits int) (priKey, pubKey string, err error) {
	if bits <= 0 {
		bits = 2048
	}
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return ``, ``, err
	}
	priBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	priBlock := &pem.Block{Type: `RSA PRIVATE KEY`, Bytes: priBytes}
	priKey = string(pem.EncodeToMemory(priBlock))
	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return ``, ``, err
	}
	pubBlock := &pem.Block{Type: `PUBLIC KEY`, Bytes: pubBytes}
	pubKey = string(pem.EncodeToMemory(pubBlock))
	return priKey, pubKey, nil
}

/* parseRsaPublicKey 兼容 PKIX(SPKI) 与 PKCS1 两种公钥 PEM；openssl rsa -RSAPublicKey_out 出的是后者 by:Leftyer dt:2024-08-06 */
func parseRsaPublicKey(der []byte) (*rsa.PublicKey, error) {
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err == nil {
		key, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New(`public key is not RSA`)
		}
		return key, nil
	}
	/* 退化到 PKCS1：老工具链只吐 "RSA PUBLIC KEY" 块，直接按 PKIX 解析会失败 */
	key, pkcs1Err := x509.ParsePKCS1PublicKey(der)
	if pkcs1Err != nil {
		return nil, fmt.Errorf(`解析 RSA 公钥: %w`, err)
	}
	return key, nil
}

/* parseRsaPrivateKey 兼容 PKCS1 与 PKCS8；openssl genpkey 默认出 PKCS8，只有前者会让签名直接失败 by:Leftyer dt:2024-08-06 */
func parseRsaPrivateKey(der []byte) (*rsa.PrivateKey, error) {
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New(`private key is not RSA`)
	}
	return key, nil
}

/* RsaEncrypt RSA-OAEP（SHA256）加密，用于加密对称密钥与短载荷 by:Leftyer dt:2024-08-06 */
func RsaEncrypt(plainText, pubKey string) (string, error) {
	if plainText == `` || pubKey == `` {
		return ``, errEmptyInput
	}
	block, _ := pem.Decode([]byte(pubKey))
	if block == nil {
		return ``, errors.New(`invalid public key`)
	}
	pub, err := parseRsaPublicKey(block.Bytes)
	if err != nil {
		return ``, err
	}
	cipherData, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, []byte(plainText), nil)
	if err != nil {
		return ``, err
	}
	return base64.StdEncoding.EncodeToString(cipherData), nil
}

/* RsaDecrypt RSA-OAEP（SHA256）解密 by:Leftyer dt:2024-08-06 */
func RsaDecrypt(cipherText, priKey string) (string, error) {
	if cipherText == `` || priKey == `` {
		return ``, errEmptyInput
	}
	block, _ := pem.Decode([]byte(priKey))
	if block == nil {
		return ``, errors.New(`invalid private key`)
	}
	privateKey, err := parseRsaPrivateKey(block.Bytes)
	if err != nil {
		return ``, err
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return ``, err
	}
	plainData, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privateKey, data, nil)
	if err != nil {
		return ``, err
	}
	return string(plainData), nil
}

/* RsaSign RSA-PKCS1v15（SHA256）签名，用于软件签名、接口认证与发证 by:Leftyer dt:2024-08-06 */
func RsaSign(data, priKey string) (string, error) {
	if data == `` || priKey == `` {
		return ``, errEmptyInput
	}
	block, _ := pem.Decode([]byte(priKey))
	if block == nil {
		return ``, errors.New(`invalid private key`)
	}
	/* 与 RsaDecrypt 同一套解析：openssl genpkey 出的 PKCS8 私钥也要能签 */
	privateKey, err := parseRsaPrivateKey(block.Bytes)
	if err != nil {
		return ``, err
	}
	h := sha256.New()
	h.Write([]byte(data))
	signData, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return ``, err
	}
	return base64.StdEncoding.EncodeToString(signData), nil
}

/* RsaVerify RSA-PKCS1v15（SHA256）验签 by:Leftyer dt:2024-08-06 */
func RsaVerify(data, sign, pubKey string) error {
	if data == `` || sign == `` || pubKey == `` {
		return errEmptyInput
	}
	block, _ := pem.Decode([]byte(pubKey))
	if block == nil {
		return errors.New(`invalid public key`)
	}
	pub, err := parseRsaPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	h := sha256.New()
	h.Write([]byte(data))
	signData, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf(`解码 RSA 签名: %w`, err)
	}
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, h.Sum(nil), signData)
}

/* UrlEncode URL 转义，用于查询串与表单编码 by:Leftyer dt:2024-08-06 */
func UrlEncode(str string) string {
	return url.QueryEscape(str)
}

/* UrlDecode URL 反转义 by:Leftyer dt:2024-08-06 */
func UrlDecode(str string) (string, error) {
	return url.QueryUnescape(str)
}

/*##################################### 口令哈希 开始 #####################################*/

/*
 * argon2id 校验侧的参数上限：库里的哈希串若被人改成 m=4G 这类值，argon2 会直接申请数 GB 内存
 * 上限取本库生成值的数量级（m=64MB t=3 p=4）再留 4~8 倍余量，正常哈希不会越界
 * by:Leftyer dt:2024-08-06
 */
const (
	argon2MaxMemory   = 1 << 20
	argon2MaxTime     = 32
	argon2MaxParallel = 32
)

/* Argon2idHash 口令哈希，OWASP 2024 首选，m=64MB t=3 p=4，盐与参数内嵌结果 by:Leftyer dt:2024-08-06 */
func Argon2idHash(password string) (string, error) {
	if password == `` {
		return ``, errors.New(`empty password`)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return ``, err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf(`$argon2id$v=19$m=65536,t=3,p=4$%s$%s`, b64Salt, b64Hash), nil
}

/* Argon2idVerify 校验口令与 Argon2id 哈希是否匹配 by:Leftyer dt:2024-08-06 */
func Argon2idVerify(password, encodedHash string) (bool, error) {
	if password == `` || encodedHash == `` {
		return false, errEmptyInput
	}
	parts := strings.Split(encodedHash, `$`)
	if len(parts) != 6 {
		return false, errors.New(`invalid hash format`)
	}
	/* 只认 argon2id + v=19：其它变体（argon2i/argon2d）用 IDKey 算出来必定不等，早点说清楚而不是报"密码错" */
	if parts[1] != `argon2id` || parts[2] != `v=19` {
		return false, errors.New(`unsupported argon2 variant`)
	}
	var memory, time uint32
	var parallelism uint8
	n, err := fmt.Sscanf(parts[3], `m=%d,t=%d,p=%d`, &memory, &time, &parallelism)
	if err != nil {
		return false, fmt.Errorf(`解析 Argon2 参数: %w`, err)
	}
	if n != 3 {
		return false, errors.New(`invalid argon2 params`)
	}
	if memory == 0 || time == 0 || parallelism == 0 {
		return false, errors.New(`invalid argon2 params`)
	}
	/* 参数来自库里的哈希串，超出上限的 m 会让 argon2 直接申请数 GB 内存，先拦住 */
	if memory > argon2MaxMemory || time > argon2MaxTime || parallelism > argon2MaxParallel {
		return false, errors.New(`argon2 params out of range`)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf(`解码 Argon2 salt: %w`, err)
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf(`解码 Argon2 hash: %w`, err)
	}
	if len(hash) == 0 {
		return false, errors.New(`invalid argon2 hash`)
	}
	computedHash := argon2.IDKey([]byte(password), salt, time, memory, parallelism, uint32(len(hash)))
	if subtle.ConstantTimeCompare(hash, computedHash) == 1 {
		return true, nil
	}
	return false, nil
}

/* bcryptMaxInput bcrypt 实际参与运算的最大字节数，超出部分会被丢弃或直接报错 by:Leftyer dt:2024-08-06 */
const bcryptMaxInput = 72

/* BcryptHash Bcrypt 口令哈希（老方案），cost=12 by:Leftyer dt:2024-08-06 */
func BcryptHash(password string) (string, error) {
	if password == `` {
		return ``, errors.New(`empty password`)
	}
	bytes, err := bcrypt.GenerateFromPassword(bcryptInput(password), 12)
	if err != nil {
		return ``, err
	}
	return string(bytes), nil
}

/* BcryptVerify 校验口令与 Bcrypt 哈希是否匹配 by:Leftyer dt:2024-08-06 */
func BcryptVerify(password, hash string) bool {
	if password == `` || hash == `` {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), bcryptInput(password))
	return err == nil
}

/*
 * bcryptInput 生成 bcrypt 入参：不足 72 字节原样返回，超长先取 SHA256 十六进制（64 字节）
 * bcrypt 本身只取前 72 字节，新版 x/crypto 对超长入参直接报错——24 个汉字以上的口令
 * 会以英文原文错误把改密拦住；先摘要后长度恒定，且历史上从未成功存过超长口令，不影响旧哈希
 * by:Leftyer dt:2024-08-06
 */
func bcryptInput(password string) []byte {
	if len(password) <= bcryptMaxInput {
		return []byte(password)
	}
	sum := sha256.Sum256([]byte(password))
	return []byte(hex.EncodeToString(sum[:]))
}

/*##################################### 口令哈希 结束 #####################################*/
