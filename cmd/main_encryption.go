/** main_encryption.go 加密子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LeftyerPro/more-kit/pkg/morekit"
)

/**验证必需参数 by:Leftyer dt:2024-08-06 */
func need(usage string, vals ...string) {
	for _, v := range vals {
		if v == `` {
			fmt.Println(usage)
			os.Exit(1)
		}
	}
}

/** 出错时退出 by:Leftyer dt:2024-08-06 */
func must(label string, err error) {
	if err != nil {
		fmt.Println(label, `err:`, err)
		os.Exit(1)
	}
}

/** encryptionSubCommands 是 -c 的帮助文案，新增算法时必须在这里追加，否则用户看不到该子命令 by:Leftyer dt:2024-08-06 */
const encryptionSubCommands = `sub-command: enc-md5|enc-sha1|enc-sha256|enc-sha512|enc-hmac-sha256|enc-hmac-sha512|
enc-base64|dec-base64|enc-base64url|dec-base64url|enc-url|dec-url|
enc-aes-gcm|dec-aes-gcm|enc-aes-cbc|dec-aes-cbc|enc-des|dec-des|enc-rsa-gen|enc-rsa-enc|
dec-rsa|enc-rsa-sign|enc-rsa-verify|enc-arg2id|ver-arg2id|enc-bcrypt|ver-bcrypt`

/** 所有加密/哈希/编码操作的子命令分发器 by:Leftyer dt:2024-08-06 */
func runEncryption(fs *flag.FlagSet) {
	var (
		cmd    = fs.String(`c`, ``, encryptionSubCommands)
		str    = fs.String(`s`, ``, `input string`)
		key    = fs.String(`k`, ``, `key (hmac/aes/des/rsa/argon2id-verify/bcrypt-verify)`)
		pubKey = fs.String(`pub`, ``, `public key pem (rsa-enc/rsa-verify)`)
		priKey = fs.String(`pri`, ``, `private key pem (rsa-dec/rsa-sign)`)
		sign   = fs.String(`sig`, ``, `signature (rsa-verify)`)
		bits   = fs.Int(`b`, 2048, `rsa key bits (enc-rsa-gen)`)
	)
	_ = fs.Parse(os.Args[2:])

	switch *cmd {

	/**-------------------- Hash Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `enc-md5`:
		need(`enc-md5: need -s string`, *str)
		fmt.Println(`md5 →`, morekit.EncMd5(*str))

	case `enc-sha1`:
		need(`enc-sha1: need -s string`, *str)
		fmt.Println(`sha1 →`, morekit.EncSha1(*str))

	case `enc-sha256`:
		need(`enc-sha256: need -s string`, *str)
		fmt.Println(`sha256 →`, morekit.EncSha256(*str))

	case `enc-sha512`:
		need(`enc-sha512: need -s string`, *str)
		fmt.Println(`sha512 →`, morekit.EncSha512(*str))

	case `enc-hmac-sha256`:
		need(`enc-hmac-sha256: need -s string -k key`, *str, *key)
		fmt.Println(`hmac-sha256 →`, morekit.EncHmacSha256(*str, *key))

	case `enc-hmac-sha512`:
		need(`enc-hmac-sha512: need -s string -k key`, *str, *key)
		fmt.Println(`hmac-sha512 →`, morekit.EncHmacSha512(*str, *key))
	/**-------------------- Hash End -------------------- by:Leftyer dt:2024-08-06 */

	/**-------------------- Encoding Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `enc-base64`:
		need(`enc-base64: need -s string`, *str)
		fmt.Println(`base64 →`, morekit.EncBase64Encode(*str))

	case `dec-base64`:
		need(`dec-base64: need -s base64string`, *str)
		out, err := morekit.EncBase64Decode(*str)
		must(`dec-base64`, err)
		fmt.Println(`dec-base64 →`, out)

	case `enc-base64url`:
		need(`enc-base64url: need -s string`, *str)
		fmt.Println(`base64url →`, morekit.EncBase64URLEncode(*str))

	case `dec-base64url`:
		need(`dec-base64url: need -s base64urlstring`, *str)
		out, err := morekit.EncBase64URLDecode(*str)
		must(`dec-base64url`, err)
		fmt.Println(`dec-base64url →`, out)

	case `enc-url`:
		need(`enc-url: need -s string`, *str)
		fmt.Println(`url-encode →`, morekit.EncUrlEncode(*str))

	case `dec-url`:
		need(`dec-url: need -s urlencodedstring`, *str)
		out, err := morekit.EncUrlDecode(*str)
		must(`dec-url`, err)
		fmt.Println(`dec-url →`, out)
	/**-------------------- Encoding End -------------------- by:Leftyer dt:2024-08-06 */

	/**-------------------- Symmetric Encryption Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `enc-aes-gcm`:
		need(`enc-aes-gcm: need -s plaintext -k key(16/24/32 bytes)`, *str, *key)
		out, err := morekit.EncAesGcmEncrypt(*str, *key)
		must(`enc-aes-gcm`, err)
		fmt.Println(`aes-gcm →`, out)

	case `dec-aes-gcm`:
		need(`dec-aes-gcm: need -s ciphertext -k key`, *str, *key)
		out, err := morekit.EncAesGcmDecrypt(*str, *key)
		must(`dec-aes-gcm`, err)
		fmt.Println(`dec-aes-gcm →`, out)

	case `enc-aes-cbc`:
		need(`enc-aes-cbc: need -s plaintext -k key(16/24/32 bytes)`, *str, *key)
		out, err := morekit.EncAesCbcEncrypt(*str, *key)
		must(`enc-aes-cbc`, err)
		fmt.Println(`aes-cbc →`, out)

	case `dec-aes-cbc`:
		need(`dec-aes-cbc: need -s ciphertext -k key`, *str, *key)
		out, err := morekit.EncAesCbcDecrypt(*str, *key)
		must(`dec-aes-cbc`, err)
		fmt.Println(`dec-aes-cbc →`, out)

	case `enc-des`:
		need(`enc-des: need -s plaintext -k key(8 bytes)`, *str, *key)
		out, err := morekit.EncDesEncrypt(*str, *key)
		must(`enc-des`, err)
		fmt.Println(`des →`, out)

	case `dec-des`:
		need(`dec-des: need -s ciphertext -k key`, *str, *key)
		out, err := morekit.EncDesDecrypt(*str, *key)
		must(`dec-des`, err)
		fmt.Println(`dec-des →`, out)
	/**-------------------- Symmetric Encryption End -------------------- by:Leftyer dt:2024-08-06 */

	/**-------------------- RSA Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `enc-rsa-gen`:
		pri, pub, err := morekit.EncRsaGenerateKey(*bits)
		must(`enc-rsa-gen`, err)
		fmt.Println(`--- RSA PRIVATE KEY ---`)
		fmt.Println(pri)
		fmt.Println(`--- PUBLIC KEY ---`)
		fmt.Println(pub)

	case `enc-rsa-enc`:
		need(`enc-rsa-enc: need -s plaintext -pub publicKey`, *str, *pubKey)
		out, err := morekit.EncRsaEncrypt(*str, *pubKey)
		must(`enc-rsa-enc`, err)
		fmt.Println(`rsa-enc →`, out)

	case `dec-rsa`:
		need(`dec-rsa: need -s ciphertext -pri privateKey`, *str, *priKey)
		out, err := morekit.EncRsaDecrypt(*str, *priKey)
		must(`dec-rsa`, err)
		fmt.Println(`rsa-dec →`, out)

	case `enc-rsa-sign`:
		need(`enc-rsa-sign: need -s data -pri privateKey`, *str, *priKey)
		out, err := morekit.EncRsaSign(*str, *priKey)
		must(`enc-rsa-sign`, err)
		fmt.Println(`rsa-sign →`, out)

	case `enc-rsa-verify`:
		need(`enc-rsa-verify: need -s data -sig signature -pub publicKey`, *str, *sign, *pubKey)
		if err := morekit.EncRsaVerify(*str, *sign, *pubKey); err != nil {
			fmt.Println(`rsa-verify → false:`, err)
			os.Exit(1)
		}
		fmt.Println(`rsa-verify → true`)
	/**-------------------- RSA End -------------------- by:Leftyer dt:2024-08-06 */

	/**-------------------- Password Hash Begin -------------------- by:Leftyer dt:2024-08-06 */
	case `enc-arg2id`:
		need(`enc-arg2id: need -s password`, *str)
		out, err := morekit.EncArgon2idHash(*str)
		must(`enc-arg2id`, err)
		fmt.Println(`argon2id →`, out)

	case `ver-arg2id`:
		need(`ver-arg2id: need -s password -k hash`, *str, *key)
		ok, err := morekit.EncArgon2idVerify(*str, *key)
		if err != nil || !ok {
			fmt.Println(`argon2id-verify → false`)
			os.Exit(1)
		}
		fmt.Println(`argon2id-verify → true`)

	case `enc-bcrypt`:
		need(`enc-bcrypt: need -s password`, *str)
		out, err := morekit.EncBcryptHash(*str)
		must(`enc-bcrypt`, err)
		fmt.Println(`bcrypt →`, out)

	case `ver-bcrypt`:
		need(`ver-bcrypt: need -s password -k hash`, *str, *key)
		if !morekit.EncBcryptVerify(*str, *key) {
			fmt.Println(`bcrypt-verify → false`)
			os.Exit(1)
		}
		fmt.Println(`bcrypt-verify → true`)
	/**-------------------- Password Hash End -------------------- by:Leftyer dt:2024-08-06 */

	default:
		fmt.Println(`encryption: need -c <cmd>
		Hash:              enc-md5 | enc-sha1 | enc-sha256 | enc-sha512 | enc-hmac-sha256 | enc-hmac-sha512
		Encoding:          enc-base64 | dec-base64 | enc-base64url | dec-base64url | enc-url | dec-url
		Symmetric Encrypt: enc-aes-gcm | dec-aes-gcm | enc-aes-cbc | dec-aes-cbc | enc-des | dec-des
		RSA:               enc-rsa-gen | enc-rsa-enc | dec-rsa | enc-rsa-sign | enc-rsa-verify
		Password Hash:     enc-arg2id | ver-arg2id | enc-bcrypt | ver-bcrypt`)
		os.Exit(1)
	}
}
