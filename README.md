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
 morekit -v 0.2.3


# reference
import "gitee.com/Leftyer/more-kit/pkg/morekit"

```

 ## Library Usage
 ```bash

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

# Process Start
_ = morekit.ProcessStart("/bin/sleep", []string{"1"}, "")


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

# File Read Large Stream (GB big file low memory)
_, _ = morekit.FileReadLarge("big-log.txt")

# File write
_ = morekit.FileWrite("note.txt", "hello", false)

# File build name
name := morekit.BuildFileName("_debug.log")

# File safe name (replace illegal chars, empty fallback "export")
_ = morekit.FileSafeName("a/b:c*?.dfd")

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

# Version compare (-1=old 0=same 1=new)
_ = morekit.VersionCompare("1.0.0", "1.0.1")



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

# SQL log (replace $n placeholder with args for logging)
_ = morekit.DBLogSql("SELECT * FROM t WHERE id=$1 AND name=$2", 1, "kit")



# /*---------------  Repository Area ---------------*/

# 定义实体（嵌入 BaseEntity）
type User struct {
	morekit.BaseEntity
	Account string `db:"account" json:"account"`
}

# 定义 DTO（嵌入实体，追加查询条件与排序字段）
type UserDto struct {
	User
	AccountLike string `db:"-" json:"accountLike,omitempty"`
	SortField   string `db:"-" json:"sortField,omitempty"`
	SortType    string `db:"-" json:"sortType,omitempty"`
}

# 实现条件构建（返回参数并拼接 AND 条件）
func buildUserWhere(dto UserDto, sb *strings.Builder) ([]any, error) { ... }

# 创建仓储并调用 CRUD
repo := morekit.BaseRepo[User](db, "sys_user", buildUserWhere)
user, _ := repo.GetSingle(ctx, dto)
page, _ := repo.GetPage(ctx, dto)

# /*---------------  Network Area ---------------*/

# Network IsPortActivate(TCP)
isOk := morekit.NetworkIsPortActivate(8080)

# Network FreePort(TCP 2000–60000)
p := morekit.NetworkGetFreePort()



# /*---------------  Encoding Area ---------------*/

# Decode text (auto UTF-8/GBK, strip BOM)
s, _ := morekit.DecodeText(rawBytes)

# Encode UTF-8 to GBK
gbk, _ := morekit.EncodeGBK("中文")



# /*---------------  Mapper Area ---------------*/
type UserDTO struct{ Id string }
type UserDB struct{ Id string }
dto := morekit.MapperSingle[UserDB, UserDTO](dbModel)

var dbList []UserDB
dtoList := morekit.MapperBatch[UserDB, UserDTO](dbList)
```

 ## License
 MIT – see [LICENSE](LICENSE) for details.
