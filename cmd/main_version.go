/*
 * main_version.go main-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package main

import (
	"flag"
	"fmt"
)

const version = "0.2.8"

/* Version by:Leftyer dt:2025-11-01 */
func runVersion(fs *flag.FlagSet) {
	if fs != nil {
		_ = fs.Parse([]string{})
	}
	fmt.Println("more-kit version", version)
}

/* Help by:Leftyer dt:2025-11-01 */
func runHelp(fs *flag.FlagSet) {
	if fs != nil {
		_ = fs.Parse([]string{})
	}

	fmt.Println("usage: morekit <command> [<args>]")
	fmt.Println()
	fmt.Println("global flags:")
	fmt.Println("  -h, help      show this help")
	fmt.Println("  -v, version   show version")
	fmt.Println()
	fmt.Println("commands:")
	fmt.Println("  device      device utilities")
	fmt.Println("  comp        lossless image compression")
	fmt.Println("  folder      folder copy / check / clear")
	fmt.Println("  file        file read / write / copy / check")
	fmt.Println("  json        json read / write")
	fmt.Println("  gob         gob read / write")
	fmt.Println("  encryption  encryption / hash / encoding tools")
	fmt.Println("  utility     utility tools (appdata-path)")
	fmt.Println("  date        date utilities")
	fmt.Println("  repository  generic repository CRUD demo")
	fmt.Println()
	fmt.Println("device flags:")
	fmt.Println("  -id          device HostID")
	fmt.Println("  -name        hostname")
	fmt.Println("  -info        full host.InfoStat")
	fmt.Println("  -boot        boot time")
	fmt.Println("  -uuid        BIOS UUID")
	fmt.Println("  -cpu         CPU model")
	fmt.Println("  -cores       CPU cores")
	fmt.Println("  -mem         memory GB")
	fmt.Println("  -disk        disk total GB")
	fmt.Println("  -ips         IPv4 list")
	fmt.Println("  -macs        MAC list")
	fmt.Println("  -ip          default outbound IP")
	fmt.Println()
	fmt.Println("comp flags:")
	fmt.Println("  -c image     compress image")
	fmt.Println("  -i           input file path")
	fmt.Println("  -o           output file path")
	fmt.Println("  -t           output file type (1:webp 2:jpeg 3:png)")
	fmt.Println()
	fmt.Println("folder flags:")
	fmt.Println("  -c           sub-command: copy|exist|clear")
	fmt.Println("  -s           source folder path")
	fmt.Println("  -d           destination folder path (copy only)")
	fmt.Println("  -clear       auto clear if exist (exist only, 0/1)")
	fmt.Println()
	fmt.Println("file flags:")
	fmt.Println("  -c           sub-command: copy|exist|read|write")
	fmt.Println("  -s           source file path")
	fmt.Println("  -d           destination file path (copy/write only)")
	fmt.Println("  -t           text content (write only)")
	fmt.Println()
	fmt.Println("json flags:")
	fmt.Println("  -c           sub-command: read|write")
	fmt.Println("  -p           json file path")
	fmt.Println()
	fmt.Println("gob flags:")
	fmt.Println("  -c           sub-command: read|write")
	fmt.Println("  -p           gob file path")
	fmt.Println()
	fmt.Println("encryption flags:")
	fmt.Println("  -c            sub-command:")
	fmt.Println("                 Hash: enc-md5|enc-sha1|enc-sha256|enc-sha512")
	fmt.Println("                       enc-hmac-sha256|enc-hmac-sha512")
	fmt.Println("                 Encoding: enc-base64|dec-base64|enc-base64url|dec-base64url")
	fmt.Println("                            enc-url|dec-url")
	fmt.Println("                 Symmetric: enc-aes-gcm|dec-aes-gcm|enc-aes-cbc|dec-aes-cbc")
	fmt.Println("                             enc-des|dec-des")
	fmt.Println("                 RSA:       enc-rsa-gen|enc-rsa-enc|dec-rsa")
	fmt.Println("                             enc-rsa-sign|enc-rsa-verify")
	fmt.Println("                 Password:  enc-arg2id|ver-arg2id|enc-bcrypt|ver-bcrypt")
	fmt.Println("  -s            input string")
	fmt.Println("  -k            key (hmac/aes/des/argon2id-verify/bcrypt-verify)")
	fmt.Println("  -pub          public key pem (enc-rsa-enc/enc-rsa-verify)")
	fmt.Println("  -pri          private key pem (dec-rsa/enc-rsa-sign)")
	fmt.Println("  -sig          signature (enc-rsa-verify)")
	fmt.Println("  -b            rsa key bits, default 2048 (enc-rsa-gen)")
	fmt.Println()
	fmt.Println("utility flags:")
	fmt.Println("  -c            sub-command: appdata-path")
	fmt.Println("  -n            app name (appdata-path)")
	fmt.Println()
	fmt.Println("date flags:")
	fmt.Println("  -c            sub-command: format-day")
	fmt.Println("  -s            input date string")
	fmt.Println()
	fmt.Println("examples:")
	fmt.Println("  morekit -h")
	fmt.Println("  morekit device   -info")
	fmt.Println("  morekit comp     -c image -i input.png -o output.webp -t 1")
	fmt.Println("  morekit folder   -c copy -s src -d dst")
	fmt.Println("  morekit folder   -c clear -s path")
	fmt.Println("  morekit file     -c read  -s path")
	fmt.Println("  morekit json     -c read  -p path")
	fmt.Println("  morekit gob      -c read  -p path")
	fmt.Println("  morekit encryption -c enc-md5 -s 'hello'")
	fmt.Println("  morekit encryption -c enc-aes-gcm -s 'secret' -k 'my-32-byte-key-1234567890abc'")
	fmt.Println("  morekit encryption -c enc-rsa-gen -b 2048")
	fmt.Println("  morekit encryption -c enc-arg2id -s 'mypassword'")
	fmt.Println("  morekit utility  -c appdata-path -n MyApp")
	fmt.Println("  morekit date     -c format-day -s '2025-11-18T14:23:45Z'")
	fmt.Println("  morekit repository")
}
