/** main_encryption.go 加密子命令 by:Leftyer dt:2024-08-06 */

package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Leftyer/more-kit/pkg/morekit"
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

/** 是 -c 的帮助文案，新增算法时必须在这里追加，否则用户看不到该子命令 by:Leftyer dt:2024-08-06 */
const encryptionSubCommands = `sub-command: enc-md5|enc-sha1|enc-sha256|enc-sha512|enc-hmac-sha256|enc-hmac-sha512|
enc-base64|dec-base64|enc-base64url|dec-base64url|enc-url|dec-url|
enc-aes-gcm|dec-aes-gcm|enc-aes-cbc|dec-aes-cbc|enc-des|dec-des|enc-rsa-gen|enc-rsa-enc|
dec-rsa|enc-rsa-sign|enc-rsa-verify|enc-arg2id|ver-arg2id|enc-bcrypt|ver-bcrypt`

/** 子命令入参快照：解一次 flag 指针，处理函数只认值，避免每条分支重复写 *str 这类解引用 by:Leftyer dt:2026-12-23 */
type encArgs struct {
	str    string
	key    string
	pubKey string
	priKey string
	sign   string
	bits   int
}

/** 子命令处理表：新增算法在这里登记一行，同时补 encryptionSubCommands 与 default 文案 by:Leftyer dt:2026-12-23 */
var encHandlers = map[string]func(encArgs){
	/**-------------------- Hash -------------------- by:Leftyer dt:2024-08-06 */
	`enc-md5`: func(a encArgs) {
		need(`enc-md5: need -s string`, a.str)
		fmt.Println(`md5 →`, morekit.EncMd5(a.str))
	},
	`enc-sha1`: func(a encArgs) {
		need(`enc-sha1: need -s string`, a.str)
		fmt.Println(`sha1 →`, morekit.EncSha1(a.str))
	},
	`enc-sha256`: func(a encArgs) {
		need(`enc-sha256: need -s string`, a.str)
		fmt.Println(`sha256 →`, morekit.EncSha256(a.str))
	},
	`enc-sha512`: func(a encArgs) {
		need(`enc-sha512: need -s string`, a.str)
		fmt.Println(`sha512 →`, morekit.EncSha512(a.str))
	},
	`enc-hmac-sha256`: func(a encArgs) {
		need(`enc-hmac-sha256: need -s string -k key`, a.str, a.key)
		fmt.Println(`hmac-sha256 →`, morekit.EncHmacSha256(a.str, a.key))
	},
	`enc-hmac-sha512`: func(a encArgs) {
		need(`enc-hmac-sha512: need -s string -k key`, a.str, a.key)
		fmt.Println(`hmac-sha512 →`, morekit.EncHmacSha512(a.str, a.key))
	},

	/**-------------------- Encoding -------------------- by:Leftyer dt:2024-08-06 */
	`enc-base64`: func(a encArgs) {
		need(`enc-base64: need -s string`, a.str)
		fmt.Println(`base64 →`, morekit.EncBase64Encode(a.str))
	},
	`dec-base64`: func(a encArgs) {
		need(`dec-base64: need -s base64string`, a.str)
		out, err := morekit.EncBase64Decode(a.str)
		must(`dec-base64`, err)
		fmt.Println(`dec-base64 →`, out)
	},
	`enc-base64url`: func(a encArgs) {
		need(`enc-base64url: need -s string`, a.str)
		fmt.Println(`base64url →`, morekit.EncBase64URLEncode(a.str))
	},
	`dec-base64url`: func(a encArgs) {
		need(`dec-base64url: need -s base64urlstring`, a.str)
		out, err := morekit.EncBase64URLDecode(a.str)
		must(`dec-base64url`, err)
		fmt.Println(`dec-base64url →`, out)
	},
	`enc-url`: func(a encArgs) {
		need(`enc-url: need -s string`, a.str)
		fmt.Println(`url-encode →`, morekit.EncUrlEncode(a.str))
	},
	`dec-url`: func(a encArgs) {
		need(`dec-url: need -s urlencodedstring`, a.str)
		out, err := morekit.EncUrlDecode(a.str)
		must(`dec-url`, err)
		fmt.Println(`dec-url →`, out)
	},

	/**-------------------- Symmetric Encryption -------------------- by:Leftyer dt:2024-08-06 */
	`enc-aes-gcm`: func(a encArgs) {
		need(`enc-aes-gcm: need -s plaintext -k key(16/24/32 bytes)`, a.str, a.key)
		out, err := morekit.EncAesGcmEncrypt(a.str, a.key)
		must(`enc-aes-gcm`, err)
		fmt.Println(`aes-gcm →`, out)
	},
	`dec-aes-gcm`: func(a encArgs) {
		need(`dec-aes-gcm: need -s ciphertext -k key`, a.str, a.key)
		out, err := morekit.EncAesGcmDecrypt(a.str, a.key)
		must(`dec-aes-gcm`, err)
		fmt.Println(`dec-aes-gcm →`, out)
	},
	`enc-aes-cbc`: func(a encArgs) {
		need(`enc-aes-cbc: need -s plaintext -k key(16/24/32 bytes)`, a.str, a.key)
		out, err := morekit.EncAesCbcEncrypt(a.str, a.key)
		must(`enc-aes-cbc`, err)
		fmt.Println(`aes-cbc →`, out)
	},
	`dec-aes-cbc`: func(a encArgs) {
		need(`dec-aes-cbc: need -s ciphertext -k key`, a.str, a.key)
		out, err := morekit.EncAesCbcDecrypt(a.str, a.key)
		must(`dec-aes-cbc`, err)
		fmt.Println(`dec-aes-cbc →`, out)
	},
	`enc-des`: func(a encArgs) {
		need(`enc-des: need -s plaintext -k key(8 bytes)`, a.str, a.key)
		out, err := morekit.EncDesEncrypt(a.str, a.key)
		must(`enc-des`, err)
		fmt.Println(`des →`, out)
	},
	`dec-des`: func(a encArgs) {
		need(`dec-des: need -s ciphertext -k key`, a.str, a.key)
		out, err := morekit.EncDesDecrypt(a.str, a.key)
		must(`dec-des`, err)
		fmt.Println(`dec-des →`, out)
	},

	/**-------------------- RSA -------------------- by:Leftyer dt:2024-08-06 */
	`enc-rsa-gen`: func(a encArgs) {
		pri, pub, err := morekit.EncRsaGenerateKey(a.bits)
		must(`enc-rsa-gen`, err)
		fmt.Println(`--- RSA PRIVATE KEY ---`)
		fmt.Println(pri)
		fmt.Println(`--- PUBLIC KEY ---`)
		fmt.Println(pub)
	},
	`enc-rsa-enc`: func(a encArgs) {
		need(`enc-rsa-enc: need -s plaintext -pub publicKey`, a.str, a.pubKey)
		out, err := morekit.EncRsaEncrypt(a.str, a.pubKey)
		must(`enc-rsa-enc`, err)
		fmt.Println(`rsa-enc →`, out)
	},
	`dec-rsa`: func(a encArgs) {
		need(`dec-rsa: need -s ciphertext -pri privateKey`, a.str, a.priKey)
		out, err := morekit.EncRsaDecrypt(a.str, a.priKey)
		must(`dec-rsa`, err)
		fmt.Println(`rsa-dec →`, out)
	},
	`enc-rsa-sign`: func(a encArgs) {
		need(`enc-rsa-sign: need -s data -pri privateKey`, a.str, a.priKey)
		out, err := morekit.EncRsaSign(a.str, a.priKey)
		must(`enc-rsa-sign`, err)
		fmt.Println(`rsa-sign →`, out)
	},
	`enc-rsa-verify`: func(a encArgs) {
		need(`enc-rsa-verify: need -s data -sig signature -pub publicKey`, a.str, a.sign, a.pubKey)
		if err := morekit.EncRsaVerify(a.str, a.sign, a.pubKey); err != nil {
			fmt.Println(`rsa-verify → false:`, err)
			os.Exit(1)
		}
		fmt.Println(`rsa-verify → true`)
	},

	/**-------------------- Password Hash -------------------- by:Leftyer dt:2024-08-06 */
	`enc-arg2id`: func(a encArgs) {
		need(`enc-arg2id: need -s password`, a.str)
		out, err := morekit.EncArgon2idHash(a.str)
		must(`enc-arg2id`, err)
		fmt.Println(`argon2id →`, out)
	},
	`ver-arg2id`: func(a encArgs) {
		need(`ver-arg2id: need -s password -k hash`, a.str, a.key)
		if ok, err := morekit.EncArgon2idVerify(a.str, a.key); err != nil || !ok {
			fmt.Println(`argon2id-verify → false`)
			os.Exit(1)
		}
		fmt.Println(`argon2id-verify → true`)
	},
	`enc-bcrypt`: func(a encArgs) {
		need(`enc-bcrypt: need -s password`, a.str)
		out, err := morekit.EncBcryptHash(a.str)
		must(`enc-bcrypt`, err)
		fmt.Println(`bcrypt →`, out)
	},
	`ver-bcrypt`: func(a encArgs) {
		need(`ver-bcrypt: need -s password -k hash`, a.str, a.key)
		if !morekit.EncBcryptVerify(a.str, a.key) {
			fmt.Println(`bcrypt-verify → false`)
			os.Exit(1)
		}
		fmt.Println(`bcrypt-verify → true`)
	},
}

/** 所有加密/哈希/编码操作的子命令分发器：查表执行，未登记的子命令打印帮助 by:Leftyer dt:2026-12-23 */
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

	if handler, ok := encHandlers[*cmd]; ok {
		handler(encArgs{str: *str, key: *key, pubKey: *pubKey, priKey: *priKey, sign: *sign, bits: *bits})
		return
	}
	fmt.Println(`encryption: need -c <cmd>
		Hash:              enc-md5 | enc-sha1 | enc-sha256 | enc-sha512 | enc-hmac-sha256 | enc-hmac-sha512
		Encoding:          enc-base64 | dec-base64 | enc-base64url | dec-base64url | enc-url | dec-url
		Symmetric Encrypt: enc-aes-gcm | dec-aes-gcm | enc-aes-cbc | dec-aes-cbc | enc-des | dec-des
		RSA:               enc-rsa-gen | enc-rsa-enc | dec-rsa | enc-rsa-sign | enc-rsa-verify
		Password Hash:     enc-arg2id | ver-arg2id | enc-bcrypt | ver-bcrypt`)
	os.Exit(1)
}
