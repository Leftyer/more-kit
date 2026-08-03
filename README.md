<!-- ========================================================= -->
<!-------------------------- more-kit --------------------------->
<!-- ========================================================= -->

 # more-kit
 Less can be more.

 ## Install
 ```bash
 go install gitee.com/Leftyer/more-kit@latest
 ```

 ## Quick Start
```bash
 # version
 morekit -v 0.1.10


# reference
import "gitee.com/Leftyer/more-kit/pkg/morekit"

```

 ## Library Usage
 ```bash

# /*---------------  Comp Area ---------------*/

# lossless WebP compression (fileType: 1=PNG 2=JPEG 3=WebP)
_ = morekit.CompImageWith("photo.png", "photo.webp", 3, true, 95, 144, 0, 0)

# lossy WebP compression (quality range: 0-100)
_ = morekit.CompImageWith("photo.jpg", "photo.webp", 3, false, 80, 144, 0, 0)

# high quality JPEG compression
_ = morekit.CompImageWith("raw.png", "output.jpg", 2, false, 92, 144, 0, 0)

# maximum compression PNG (best compression level)
_ = morekit.CompImageWith("icon.png", "icon_min.png", 1, true, 100, 144, 0, 0)

# PDF to lossless WebP (200 DPI, suitable for document scanning)
_ = morekit.CompWebpBrWith("doc.pdf", "doc.webp", true, 95, 200, 0, 0)

# GIF to lossless WebP (extract first frame only)
_ = morekit.CompWebpBrWith("anim.gif", "anim.webp", true, 95, 144, 0, 0)

# generate WebP thumbnail (limit max width 1280, max height 720)
_ = morekit.CompWebpBrWith("bg.jpg", "bg_thumb.webp", false, 85, 144, 1280, 720)

# batch convert images to WebP (lossy, 75 quality, max width 1920)
_ = morekit.CompWebpBrWith("source.tiff", "output.webp", false, 75, 144, 1920, 0)



# /*---------------  Device Area ---------------*/

# Platform info
_ = morekit.DeviceGetInfo()

# Device ID
_ = morekit.DeviceGetId()

# Device Name
_ = morekit.DeviceGetName()

# Boot Time
_ = morekit.DeviceGetBootTime()

# BIOS UUID
_ = morekit.DeviceGetBIOSUUID()

# CPU Name
_ = morekit.DeviceGetCPUName()

# CPU Cores
_ = morekit.DeviceGetCPUCores()

# Memory GB
_ = morekit.DeviceGetMemoryGB()

# Disk Total GB
_ = morekit.DeviceGetDiskTotalGB()

# IP List
_ = morekit.DeviceGetIPList()

# MAC List
_ = morekit.DeviceGetMACList()

# Default IP
_ = morekit.DeviceGetDefaultIP()



# /*---------------  Folder Area ---------------*/

# Folder exist 0:no clear 1:clear
_ = morekit.FolderIsExist("/tmp", 0)

# Folder copy
_ = morekit.FolderCopy("./input", "./output")

# Folder clear
_ = morekit.FolderClear("./input")

# /*---------------  File Area ---------------*/

# File exist
_ = morekit.FileIsExist("note.txt")

# File copy
_ = morekit.FileCopy("src.txt", "dst.txt")

# File read
_, _ = morekit.FileRead("note.txt")

# File write
_ = morekit.FileWrite("note.txt", "hello")

# Gob write
type CfgRe struct{ Init int }
_ = morekit.GobWrite("cfg.gob", CfgRe{Init: 1})

# Gob read
v, _ := morekit.GobRead[CfgRe]("cfg.gob")

# File upload (HTTP multipart)
cfg := morekit.FileConfig{UploadRoot: "./wwwroot/Uploads"}
# TempDir 留空时自动使用 ${UploadRoot}/temp
result, _ := morekit.FileUploadWithConfig(cfg, "images", fileHeader)
# result.SavedName / result.Size / result.Duration



# /*---------------  Json Area ---------------*/

# Json write
_ = morekit.JsonWrite("cfg.json", struct{ Host string }{"localhost"})

# Json read
_, _ = morekit.JsonRead[struct{ Host string }]("cfg.json")



# /*---------------  Encryption Area ---------------*/

# Hash MD5
_ = morekit.EncMd5("kit")

# Hash SHA1
_ = morekit.EncSha1("kit")

# Hash SHA256
_ = morekit.EncSha256("kit")

# Hash SHA512
_ = morekit.EncSha512("kit")

# HMAC-SHA256
_ = morekit.EncHmacSha256("kit", "secret")

# HMAC-SHA512
_ = morekit.EncHmacSha512("kit", "secret")

# AES-GCM encrypt (key must be 16/24/32 bytes)
ciphertext, _ := morekit.EncAesGcmEncrypt("plaintext", "32-byte-key-here-1234567890ab")
# AES-GCM decrypt
plaintext, _ := morekit.EncAesGcmDecrypt(ciphertext, "32-byte-key-here-1234567890ab")

# AES-CBC encrypt (key must be 16/24/32 bytes)
ciphertext, _ := morekit.EncAesCbcEncrypt("plaintext", "32-byte-key-here-1234567890ab")
# AES-CBC decrypt
plaintext, _ := morekit.EncAesCbcDecrypt(ciphertext, "32-byte-key-here-1234567890ab")

# DES encrypt (key must be 8 bytes)
ciphertext, _ := morekit.EncDesEncrypt("plaintext", "8bytekey")
# DES decrypt
plaintext, _ := morekit.EncDesDecrypt(ciphertext, "8bytekey")

# Base64 encode
_ = morekit.EncBase64Encode("hello")

# Base64 decode
dec, _ := morekit.EncBase64Decode("aGVsbG8=")

# Base64URL encode
_ = morekit.EncBase64URLEncode("hello/+=")

# Base64URL decode
dec, _ := morekit.EncBase64URLDecode("aGVsbG8vKyUzRA==")

# URL encode
_ = morekit.EncUrlEncode("hello kit?name=左耳&age=18")

# URL decode
dec, _ := morekit.EncUrlDecode("hello+kit%3Fname%3D%E5%B7%A6%E8%80%B3%26age%3D18")

# RSA generate 2048-bit key pair
priKey, pubKey, _ := morekit.EncRsaGenerateKey(2048)

# RSA encrypt with public key
ciphertext, _ := morekit.EncRsaEncrypt("plaintext", pubKey)

# RSA decrypt with private key
plaintext, _ := morekit.EncRsaDecrypt(ciphertext, priKey)

# RSA sign with private key
sign, _ := morekit.EncRsaSign("data", priKey)

# RSA verify with public key
_ = morekit.EncRsaVerify("data", sign, pubKey)

# Argon2id hash password
hash, _ := morekit.EncArgon2idHash("password")

# Argon2id verify password
ok, _ := morekit.EncArgon2idVerify("password", hash)

# Bcrypt hash password
hash, _ := morekit.EncBcryptHash("password")

# Bcrypt verify password
ok := morekit.EncBcryptVerify("password", hash)



# /*---------------  Utility Area ---------------*/

# Enc Md5
_ = morekit.EncMd5("kit")

# AppData Path
_ = morekit.AppDataPath("kit")



# /*---------------  Date Area ---------------*/

# Date FormatDay
_ = morekit.DateFormatDay("2025-11-18T14:23:45Z")



# /*---------------  Database Area ---------------*/

# SQLite Plain
cfg := kitdb.DBConfig{DBType: kitdb.DBTypeSQLite, DBName: "app", ConnStr: "./data", Password: ""}
db, _ := morekit.DBCore(cfg)
defer db.Close()

# SQLite Encryption
cfg := kitdb.DBConfig{DBType: kitdb.DBTypeSQLite, DBName: "app", ConnStr: "./data", Password: "123456"}
db, _ := morekit.DBCore(cfg)
defer db.Close()

# PostgreSQL
cfg := kitdb.DBConfig{DBType: kitdb.DBTypePostgreSQL, ConnStr: "host=localhost user=postgres password=123 dbname=test port=5432 sslmode=disable"}
db, _ := morekit.DBCore(cfg)
defer db.Close()



# /*---------------  Network Area ---------------*/

# Network IsPortActivate(TCP)
isOk := morekit.NetworkIsPortActivate(8080)

# Network FreePort(TCP 2000–60000)
p := morekit.NetworkGetFreePort()

```

 ## License
 MIT – see [LICENSE](LICENSE) for details.
