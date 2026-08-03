/*
 * main_encryption.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"
	"os"

	"gitee.com/Leftyer/more-kit/pkg/morekit"
)

/* Encryption by:Leftyer dt:2025-11-01 */
func runEncryption(fs *flag.FlagSet) {
	var (
		cmd     = fs.String("c", "", "sub-command: enc-md5|enc-sha1|enc-sha256|enc-sha512|enc-hmac-sha256|enc-hmac-sha512|enc-base64|dec-base64|enc-base64url|dec-base64url|enc-url|dec-url|enc-aes-gcm|dec-aes-gcm|enc-aes-cbc|dec-aes-cbc|enc-des|dec-des|enc-rsa-gen|enc-rsa-enc|dec-rsa|enc-rsa-sign|enc-rsa-verify|enc-arg2id|ver-arg2id|enc-bcrypt|ver-bcrypt")
		str     = fs.String("s", "", "input string")
		key     = fs.String("k", "", "key (hmac/aes/des/rsa/argon2id-verify/bcrypt-verify)")
		pubKey  = fs.String("pub", "", "public key pem (rsa-enc/rsa-verify)")
		priKey  = fs.String("pri", "", "private key pem (rsa-dec/rsa-sign)")
		sign    = fs.String("sig", "", "signature (rsa-verify)")
		bits    = fs.Int("b", 2048, "rsa key bits (enc-rsa-gen)")
	)
	fs.Parse(os.Args[3:])

	switch *cmd {

	/*-------------------- Hash Begin --------------------*/
	case "enc-md5":
		if *str == "" {
			fmt.Println("enc-md5: need -s string")
			os.Exit(1)
		}
		fmt.Println("md5 →", morekit.EncMd5(*str))

	case "enc-sha1":
		if *str == "" {
			fmt.Println("enc-sha1: need -s string")
			os.Exit(1)
		}
		fmt.Println("sha1 →", morekit.EncSha1(*str))

	case "enc-sha256":
		if *str == "" {
			fmt.Println("enc-sha256: need -s string")
			os.Exit(1)
		}
		fmt.Println("sha256 →", morekit.EncSha256(*str))

	case "enc-sha512":
		if *str == "" {
			fmt.Println("enc-sha512: need -s string")
			os.Exit(1)
		}
		fmt.Println("sha512 →", morekit.EncSha512(*str))

	case "enc-hmac-sha256":
		if *str == "" || *key == "" {
			fmt.Println("enc-hmac-sha256: need -s string -k key")
			os.Exit(1)
		}
		fmt.Println("hmac-sha256 →", morekit.EncHmacSha256(*str, *key))

	case "enc-hmac-sha512":
		if *str == "" || *key == "" {
			fmt.Println("enc-hmac-sha512: need -s string -k key")
			os.Exit(1)
		}
		fmt.Println("hmac-sha512 →", morekit.EncHmacSha512(*str, *key))
	/*-------------------- Hash End --------------------*/

	/*-------------------- Encoding Begin --------------------*/
	case "enc-base64":
		if *str == "" {
			fmt.Println("enc-base64: need -s string")
			os.Exit(1)
		}
		fmt.Println("base64 →", morekit.EncBase64Encode(*str))

	case "dec-base64":
		if *str == "" {
			fmt.Println("dec-base64: need -s base64string")
			os.Exit(1)
		}
		out, err := morekit.EncBase64Decode(*str)
		if err != nil {
			fmt.Println("dec-base64 err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-base64 →", out)

	case "enc-base64url":
		if *str == "" {
			fmt.Println("enc-base64url: need -s string")
			os.Exit(1)
		}
		fmt.Println("base64url →", morekit.EncBase64URLEncode(*str))

	case "dec-base64url":
		if *str == "" {
			fmt.Println("dec-base64url: need -s base64urlstring")
			os.Exit(1)
		}
		out, err := morekit.EncBase64URLDecode(*str)
		if err != nil {
			fmt.Println("dec-base64url err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-base64url →", out)

	case "enc-url":
		if *str == "" {
			fmt.Println("enc-url: need -s string")
			os.Exit(1)
		}
		fmt.Println("url-encode →", morekit.EncUrlEncode(*str))

	case "dec-url":
		if *str == "" {
			fmt.Println("dec-url: need -s urlencodedstring")
			os.Exit(1)
		}
		out, err := morekit.EncUrlDecode(*str)
		if err != nil {
			fmt.Println("dec-url err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-url →", out)
	/*-------------------- Encoding End --------------------*/

	/*-------------------- Symmetric Encryption Begin --------------------*/
	case "enc-aes-gcm":
		if *str == "" || *key == "" {
			fmt.Println("enc-aes-gcm: need -s plaintext -k key(16/24/32 bytes)")
			os.Exit(1)
		}
		out, err := morekit.EncAesGcmEncrypt(*str, *key)
		if err != nil {
			fmt.Println("enc-aes-gcm err:", err)
			os.Exit(1)
		}
		fmt.Println("aes-gcm →", out)

	case "dec-aes-gcm":
		if *str == "" || *key == "" {
			fmt.Println("dec-aes-gcm: need -s ciphertext -k key")
			os.Exit(1)
		}
		out, err := morekit.EncAesGcmDecrypt(*str, *key)
		if err != nil {
			fmt.Println("dec-aes-gcm err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-aes-gcm →", out)

	case "enc-aes-cbc":
		if *str == "" || *key == "" {
			fmt.Println("enc-aes-cbc: need -s plaintext -k key(16/24/32 bytes)")
			os.Exit(1)
		}
		out, err := morekit.EncAesCbcEncrypt(*str, *key)
		if err != nil {
			fmt.Println("enc-aes-cbc err:", err)
			os.Exit(1)
		}
		fmt.Println("aes-cbc →", out)

	case "dec-aes-cbc":
		if *str == "" || *key == "" {
			fmt.Println("dec-aes-cbc: need -s ciphertext -k key")
			os.Exit(1)
		}
		out, err := morekit.EncAesCbcDecrypt(*str, *key)
		if err != nil {
			fmt.Println("dec-aes-cbc err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-aes-cbc →", out)

	case "enc-des":
		if *str == "" || *key == "" {
			fmt.Println("enc-des: need -s plaintext -k key(8 bytes)")
			os.Exit(1)
		}
		out, err := morekit.EncDesEncrypt(*str, *key)
		if err != nil {
			fmt.Println("enc-des err:", err)
			os.Exit(1)
		}
		fmt.Println("des →", out)

	case "dec-des":
		if *str == "" || *key == "" {
			fmt.Println("dec-des: need -s ciphertext -k key")
			os.Exit(1)
		}
		out, err := morekit.EncDesDecrypt(*str, *key)
		if err != nil {
			fmt.Println("dec-des err:", err)
			os.Exit(1)
		}
		fmt.Println("dec-des →", out)
	/*-------------------- Symmetric Encryption End --------------------*/

	/*-------------------- RSA Begin --------------------*/
	case "enc-rsa-gen":
		pri, pub, err := morekit.EncRsaGenerateKey(*bits)
		if err != nil {
			fmt.Println("enc-rsa-gen err:", err)
			os.Exit(1)
		}
		fmt.Println("--- RSA PRIVATE KEY ---")
		fmt.Println(pri)
		fmt.Println("--- PUBLIC KEY ---")
		fmt.Println(pub)

	case "enc-rsa-enc":
		if *str == "" || *pubKey == "" {
			fmt.Println("enc-rsa-enc: need -s plaintext -pub publicKey")
			os.Exit(1)
		}
		out, err := morekit.EncRsaEncrypt(*str, *pubKey)
		if err != nil {
			fmt.Println("enc-rsa-enc err:", err)
			os.Exit(1)
		}
		fmt.Println("rsa-enc →", out)

	case "dec-rsa":
		if *str == "" || *priKey == "" {
			fmt.Println("dec-rsa: need -s ciphertext -pri privateKey")
			os.Exit(1)
		}
		out, err := morekit.EncRsaDecrypt(*str, *priKey)
		if err != nil {
			fmt.Println("dec-rsa err:", err)
			os.Exit(1)
		}
		fmt.Println("rsa-dec →", out)

	case "enc-rsa-sign":
		if *str == "" || *priKey == "" {
			fmt.Println("enc-rsa-sign: need -s data -pri privateKey")
			os.Exit(1)
		}
		out, err := morekit.EncRsaSign(*str, *priKey)
		if err != nil {
			fmt.Println("enc-rsa-sign err:", err)
			os.Exit(1)
		}
		fmt.Println("rsa-sign →", out)

	case "enc-rsa-verify":
		if *str == "" || *sign == "" || *pubKey == "" {
			fmt.Println("enc-rsa-verify: need -s data -sig signature -pub publicKey")
			os.Exit(1)
		}
		err := morekit.EncRsaVerify(*str, *sign, *pubKey)
		if err != nil {
			fmt.Println("rsa-verify → false:", err)
			os.Exit(1)
		}
		fmt.Println("rsa-verify → true")
	/*-------------------- RSA End --------------------*/

	/*-------------------- Password Hash Begin --------------------*/
	case "enc-arg2id":
		if *str == "" {
			fmt.Println("enc-arg2id: need -s password")
			os.Exit(1)
		}
		out, err := morekit.EncArgon2idHash(*str)
		if err != nil {
			fmt.Println("enc-arg2id err:", err)
			os.Exit(1)
		}
		fmt.Println("argon2id →", out)

	case "ver-arg2id":
		if *str == "" || *key == "" {
			fmt.Println("ver-arg2id: need -s password -k hash")
			os.Exit(1)
		}
		ok, err := morekit.EncArgon2idVerify(*str, *key)
		if err != nil || !ok {
			fmt.Println("argon2id-verify → false")
			os.Exit(1)
		}
		fmt.Println("argon2id-verify → true")

	case "enc-bcrypt":
		if *str == "" {
			fmt.Println("enc-bcrypt: need -s password")
			os.Exit(1)
		}
		out, err := morekit.EncBcryptHash(*str)
		if err != nil {
			fmt.Println("enc-bcrypt err:", err)
			os.Exit(1)
		}
		fmt.Println("bcrypt →", out)

	case "ver-bcrypt":
		if *str == "" || *key == "" {
			fmt.Println("ver-bcrypt: need -s password -k hash")
			os.Exit(1)
		}
		ok := morekit.EncBcryptVerify(*str, *key)
		if !ok {
			fmt.Println("bcrypt-verify → false")
			os.Exit(1)
		}
		fmt.Println("bcrypt-verify → true")
	/*-------------------- Password Hash End --------------------*/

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
