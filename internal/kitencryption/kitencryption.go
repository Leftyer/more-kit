/** kitencryption.go 加密/解密 by:Leftyer dt:2024-08-06 */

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
	"sync"

	"github.com/Leftyer/more-kit/internal/kitdevice"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

/** 空入参与密文过短的统一错误文案 by:Leftyer dt:2024-08-06 */
var (
	errEmptyInput       = errors.New(`empty input`)
	errCipherTooShort   = errors.New(`cipherText too short`)
	errCipherMisaligned = errors.New(`cipherText not block aligned`)
)

/** 计算 MD5 十六进制 by:Leftyer dt:2024-08-06 */
func Md5Str(str string) string {
	if str == `` {
		return ``
	}
	sum := md5.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/** SHA1 by:Leftyer dt:2024-08-06 */
func Sha1Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha1.Sum([]byte(str))
	return hex.EncodeToString(sum[:])
}

/** SHA256 by:Leftyer dt:2024-08-06 */
func Sha256Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha256.Sum256([]byte(str))
	return hex.EncodeToString(sum[:])
}

/** SHA512 by:Leftyer dt:2024-08-06 */
func Sha512Str(str string) string {
	if str == `` {
		return ``
	}
	sum := sha512.Sum512([]byte(str))
	return hex.EncodeToString(sum[:])
}

/** HMAC-SHA256 by:Leftyer dt:2024-08-06 */
func HmacSha256Str(str, key string) string {
	return hmacHex(sha256.New, str, key)
}

/** HMAC-SHA512 by:Leftyer dt:2024-08-06 */
func HmacSha512Str(str, key string) string {
	return hmacHex(sha512.New, str, key)
}

/** 按传入哈希函数算 HMAC 并返回十六进制 by:Leftyer dt:2024-08-06 */
func hmacHex(newHash func() hash.Hash, str, key string) string {
	if str == `` || key == `` {
		return ``
	}
	mac := hmac.New(newHash, []byte(key))
	mac.Write([]byte(str))
	return hex.EncodeToString(mac.Sum(nil))
}

/** 历史全生态常量：只作为存量密文与老库的一次性迁移凭据，新写入一律走机器主密钥 by:Leftyer dt:2026-12-20 */
const LegacyKey = `72e2bb1382cb4136add38afb35a9158e`

/** 主密钥派生盐，与算法版本绑定：改动等于全量换钥，必须与迁移同步上线 by:Leftyer dt:2026-12-20 */
const masterKeySalt = `more-kit/master-key/v1`

var (
	machineKeyOnce sync.Once
	machineKeyRaw  []byte
	machineKeyErr  error
)

/** 机器主密钥：Argon2id(设备指纹, 固定盐) 派生 32 字节，随机器绑定而不随源码分发 by:Leftyer dt:2026-12-20 */
func MachineKey() ([]byte, error) {
	machineKeyOnce.Do(func() {
		seed := kitdevice.GetDeviceId()
		if seed == `` {
			machineKeyErr = errors.New(`无法获取本机设备指纹，不能派生主密钥`)
			return
		}
		machineKeyRaw = argon2.IDKey([]byte(seed), []byte(masterKeySalt), 3, 64*1024, 4, 32)
	})
	return machineKeyRaw, machineKeyErr
}

/** 主密钥的 hex 形式，供 SQLCipher 口令使用 by:Leftyer dt:2026-12-20 */
func MachineKeyHex() (string, error) {
	key, err := MachineKey()
	if err != nil {
		return ``, err
	}
	return hex.EncodeToString(key), nil
}

/** 判断传入密钥是否历史常量：是则按机器主密钥处理，存量调用点无需改动 by:Leftyer dt:2026-12-20 */
func IsLegacyKey(key string) bool { return key == LegacyKey }

/** 加密侧密钥解析：历史常量换成机器主密钥，其余按调用方给的字节原样使用 by:Leftyer dt:2026-12-20 */
func encryptKeyOf(key string) ([]byte, error) {
	if IsLegacyKey(key) {
		return MachineKey()
	}
	return []byte(key), nil
}

/** AES-GCM 加密 by:Leftyer dt:2024-08-06 */
func AesGcmEncrypt(plainText, key string) (string, error) {
	if plainText == `` || key == `` {
		return ``, errEmptyInput
	}
	rawKey, err := encryptKeyOf(key)
	if err != nil {
		return ``, err
	}
	block, err := aes.NewCipher(rawKey)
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

/** AES-GCM 解密：先按主密钥解，历史常量入参失败后按历史密钥再试一次，兼容存量密文 by:Leftyer dt:2026-12-20 */
func AesGcmDecrypt(cipherText, key string) (string, error) {
	if cipherText == `` || key == `` {
		return ``, errEmptyInput
	}
	rawKey, err := encryptKeyOf(key)
	if err == nil {
		plain, decryptErr := aesGcmDecryptRaw(cipherText, rawKey)
		if decryptErr == nil {
			return plain, nil
		}
		if !IsLegacyKey(key) {
			return ``, decryptErr
		}
	}
	plain, legacyErr := aesGcmDecryptRaw(cipherText, []byte(LegacyKey))
	if legacyErr != nil {
		return ``, fmt.Errorf(`主密钥与历史密钥均无法解密: %w`, legacyErr)
	}
	return plain, nil
}

/** 按原始密钥解一次，供回退链复用 by:Leftyer dt:2026-12-20 */
func aesGcmDecryptRaw(cipherText string, rawKey []byte) (string, error) {
	if cipherText == `` {
		return ``, errEmptyInput
	}
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return ``, err
	}
	block, err := aes.NewCipher(rawKey)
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

/** AES-CBC 加密：仅为兼容存量密文保留，新数据一律走 AesGcmEncrypt，禁止新增 CBC 用途 by:Leftyer dt:2026-12-20 */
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

/** AES-CBC 解密 by:Leftyer dt:2024-08-06 */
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

/** 校验并移除 PKCS7 填充 by:Leftyer dt:2024-08-06 */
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

/** DES 加密，仅限对接老系统 by:Leftyer dt:2024-08-06 */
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

/** DES 解密 by:Leftyer dt:2024-08-06 */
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

/** 标准 Base64 编码 by:Leftyer dt:2024-08-06 */
func Base64Encode(str string) string {
	if str == `` {
		return ``
	}
	return base64.StdEncoding.EncodeToString([]byte(str))
}

/** 标准 Base64 解码 by:Leftyer dt:2024-08-06 */
func Base64Decode(str string) (string, error) {
	if str == `` {
		return ``, nil
	}
	data, err := base64.StdEncoding.DecodeString(str)
	return string(data), err
}

/** URL 安全 Base64 编码 by:Leftyer dt:2024-08-06 */
func Base64URLEncode(str string) string {
	if str == `` {
		return ``
	}
	return base64.URLEncoding.EncodeToString([]byte(str))
}

/** URL 安全 Base64 解码 by:Leftyer dt:2024-08-06 */
func Base64URLDecode(str string) (string, error) {
	if str == `` {
		return ``, nil
	}
	data, err := base64.URLEncoding.DecodeString(str)
	return string(data), err
}

/** 生成 RSA 密钥对（PEM） by:Leftyer dt:2024-08-06 */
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

/** 兼容 PKIX(SPKI) 与 PKCS1 两种公钥 PEM by:Leftyer dt:2024-08-06 */
func parseRsaPublicKey(der []byte) (*rsa.PublicKey, error) {
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err == nil {
		key, ok := parsed.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New(`public key is not RSA`)
		}
		return key, nil
	}
	key, pkcs1Err := x509.ParsePKCS1PublicKey(der)
	if pkcs1Err != nil {
		return nil, fmt.Errorf(`解析 RSA 公钥: %w`, err)
	}
	return key, nil
}

/** 兼容 PKCS1 与 PKCS8 by:Leftyer dt:2024-08-06 */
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

/** RSA-OAEP（SHA256）加密 by:Leftyer dt:2024-08-06 */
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

/** RSA-OAEP（SHA256）解密 by:Leftyer dt:2024-08-06 */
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

/** RSA-PKCS1v15（SHA256）签名 by:Leftyer dt:2024-08-06 */
func RsaSign(data, priKey string) (string, error) {
	if data == `` || priKey == `` {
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
	h := sha256.New()
	h.Write([]byte(data))
	signData, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return ``, err
	}
	return base64.StdEncoding.EncodeToString(signData), nil
}

/** RSA-PKCS1v15（SHA256）验签 by:Leftyer dt:2024-08-06 */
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

/** URL 转义，用于查询串与表单编码 by:Leftyer dt:2024-08-06 */
func UrlEncode(str string) string {
	return url.QueryEscape(str)
}

/** URL 反转义 by:Leftyer dt:2024-08-06 */
func UrlDecode(str string) (string, error) {
	return url.QueryUnescape(str)
}

/**##################################### 口令哈希 开始 ##################################### by:Leftyer dt:2024-08-06 */

/** argon2id 校验侧的参数上限 by:Leftyer dt:2024-08-06 */
const (
	argon2MaxMemory   = 1 << 20
	argon2MaxTime     = 32
	argon2MaxParallel = 32
)

/** 口令哈希 by:Leftyer dt:2024-08-06 */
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

/** 校验口令与 Argon2id 哈希是否匹配 by:Leftyer dt:2024-08-06 */
func Argon2idVerify(password, encodedHash string) (bool, error) {
	if password == `` || encodedHash == `` {
		return false, errEmptyInput
	}
	parts := strings.Split(encodedHash, `$`)
	if len(parts) != 6 {
		return false, errors.New(`invalid hash format`)
	}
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

/** bcrypt 实际参与运算的最大字节数，超出部分会被丢弃或直接报错 by:Leftyer dt:2024-08-06 */
const bcryptMaxInput = 72

/** Bcrypt 口令哈希 by:Leftyer dt:2024-08-06 */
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

/** 校验口令与 Bcrypt 哈希是否匹配；哈希损坏与口令错误一律按不匹配处理 by:Leftyer dt:2024-08-06 */
func BcryptVerify(password, hash string) bool {
	ok, _ := BcryptVerifyE(password, hash)
	return ok
}

/** 校验口令并区分“不匹配”与“哈希损坏”，调用方可据此记日志或告警 by:Leftyer dt:2026-12-20 */
func BcryptVerifyE(password, hash string) (bool, error) {
	if password == `` || hash == `` {
		return false, nil
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), bcryptInput(password))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return false, fmt.Errorf(`校验口令哈希失败: %w`, err)
}

/** 生成 bcrypt 入参：不足 72 字节原样返回 by:Leftyer dt:2024-08-06 */
func bcryptInput(password string) []byte {
	if len(password) <= bcryptMaxInput {
		return []byte(password)
	}
	sum := sha256.Sum256([]byte(password))
	return []byte(hex.EncodeToString(sum[:]))
}

/**##################################### 口令哈希 结束 ##################################### by:Leftyer dt:2024-08-06 */
