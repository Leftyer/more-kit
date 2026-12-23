<div align="center">

# more-kit

**Go infrastructure for the more family — Less can be more.**

*Device, file, JSON, GOB, encryption, date utilities, generic repository, mapper and the cross-repo sync gate.*

<br>

![go](https://img.shields.io/badge/Go-1.27-00add8)
![module](https://img.shields.io/badge/module-github.com%2FLeftyer%2Fmore--kit-00add8)
![license](https://img.shields.io/badge/license-MIT-green)

</div>

---

## 一、这是什么

`more-kit` 是 more 全家的 Go 底座：能被十多个仓库同时依赖的机器码、文件、加密、日期、泛型仓储与跨仓门禁都收在这里，业务一行不进来。

一句话：**more-kit：定位内核底座 ——托塔罗汉（Suvinda）：手托一塔，托住上面所有的楼**。

- **单模块多包**：主模块 `github.com/Leftyer/more-kit`，子模块 `shell` 与 `http` 独立打 tag
- **零业务**：只放可复用的能力，任何 `more*` 业务概念都不许下沉到这里
- **可命令行自证**：`morekit` CLI 每个能力域都有对应子命令，改完当场能跑
 ## Install
 ```bash
 go install github.com/Leftyer/more-kit@latest
 ```

 ## Quick Start
```bash
 # version
 morekit -v 0.5.0


# reference
import "github.com/Leftyer/more-kit/pkg/morekit"

```

 ## Commands

The `morekit` CLI exposes the following sub-commands (run `morekit -h` for full flag help):

| Command      | Description                                       |
| ------------ | ------------------------------------------------- |
| `version`    | show version (`-v` / `-version`)                  |
| `device`     | device / platform utilities                       |
| `folder`     | folder copy / check / clear                       |
| `file`       | file read / write / copy / check                  |
| `json`       | json read / write                                 |
| `gob`        | gob read / write                                  |
| `encryption` | encryption / hash / encoding tools                |
| `utility`    | utility tools (appdata-path)                      |
| `date`       | date utilities (format-day)                       |
| `mapper`     | DTO ↔ DB struct mapping demo (`-single`/`-batch`) |
| `repository` | generic `BaseRepo` full-CRUD demo                  |
| `kitrepo`    | built-in `kitRepository` CRUD demo (14 repos)      |

```bash
# show help (all commands & flags)
morekit -h

# generic repository demo (temp SQLite + full CRUD)
morekit repository

# built-in repository demo (9 sys + 5 biz approval tables)
morekit kitrepo

# mapper demo
morekit mapper -single
morekit mapper -batch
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

# Path exist (file or dir, empty string is false)
_ = morekit.PathExists("/tmp")

# Dir exist (no mkdir, no clear)
_ = morekit.DirExists("/tmp")

# Expand %VAR% and $VAR, undefined vars stay as-is
_ = morekit.ExpandEnvPath("%USERPROFILE%/AppData")

# Folder exist 0:no clear 1:clear (deprecated, use DirExists)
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
_ = morekit.DateFormatDay("2024-08-06T14:23:45Z")



# /*---------------  Database Area ---------------*/

# SQLite Plain
cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "app", ConnStr: "./data", Password: ""}
db, _ := morekit.DBCore(cfg)
defer db.Close()

# SQLite Encryption
cfg := morekit.DBConfig{DBType: morekit.DBTypeSQLite, DBName: "app", ConnStr: "./data", Password: "123456"}
db, _ := morekit.DBCore(cfg)
defer db.Close()

# PostgreSQL
cfg := morekit.DBConfig{DBType: morekit.DBTypePostgreSQL, ConnStr: "host=localhost user=postgres password=123 dbname=test port=5432 sslmode=disable"}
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

# 创建仓储（泛型：实体 T 与 DTO 类型参数）
repo := morekit.BaseRepo[User](db, "sys_user", buildUserWhere)

# 新增
_ = repo.Add(ctx, &User{Account: "kit"})

# 编辑
_ = repo.Edit(ctx, user)

# 删除
_ = repo.Remove(ctx, user.Id)

# 批量删除
_ = repo.BatchRemove(ctx, []string{user.Id})

# 查询单条
user, _ = repo.GetSingle(ctx, dto)

# 查询列表
list, _ := repo.GetList(ctx, dto)

# 统计数量
total, _ := repo.GetCount(ctx, dto)

# 分页查询
page, _ := repo.GetPage(ctx, dto)

# 内置仓储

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

 ## Built-in Repositories

The project ships 14 pre-built repositories (implemented in `internal/kitrepository` and surfaced through ready-to-use services in the `morekit` package). All 14 share the same `IBaseRepository[T, DTO]` interface — `Add` / `Edit` / `Remove` / `BatchRemove` / `GetSingle` / `GetList` / `GetCount` / `GetPage`. Their DDL lives in [`internal/kitschema/designer.sql`](internal/kitschema/designer.sql) and can be exercised end-to-end via:

```bash
morekit kitrepo
```

### System (9)

| Repository            | Table               | Service                      |
| --------------------- | ------------------- | ---------------------------- |
| `SysDictRepo`         | `sys_dict`          | `ManSysDictService()`        |
| `SysUserRepo`         | `sys_user`          | `ManSysUserService()`        |
| `SysLogRepo`          | `sys_log`           | `ManSysLogService()`         |
| `SysRoleRepo`         | `sys_role`          | `ManSysRoleService()`        |
| `SysOrgRepo`          | `sys_org`           | `ManSysOrgService()`         |
| `SysActionRepo`       | `sys_action`        | `ManSysActionService()`      |
| `SysRolePermisRepo`   | `sys_role_permis`   | `ManSysRolePermisService()`  |
| `SysUserOrgRoleRepo`  | `sys_user_org_role` | `ManSysUserOrgRoleService()` |
| `SysCategoryRepo`     | `sys_category`      | `ManSysCategoryService()`    |

### Approval (5)

| Repository                | Table                    | Service                           |
| ------------------------- | ------------------------ | --------------------------------- |
| `BizApprovalRepo`         | `biz_approval`           | `ManBizApprovalService()`         |
| `BizApprovalFlowRepo`     | `biz_approval_flow`      | `ManBizApprovalFlowService()`     |
| `BizApprovalFlowNodeRepo` | `biz_approval_flow_node` | `ManBizApprovalFlowNodeService()` |
| `BizApprovalRecordRepo`   | `biz_approval_record`    | `ManBizApprovalRecordService()`   |
| `BizApprovalTaskRepo`     | `biz_approval_task`      | `ManBizApprovalTaskService()`     |

 ## Reusable Modules

| Module | Public API examples |
| ------ | ------------------- |
| LLM | `LLMChat` / `LLMChatStream` / `LLMListModels` / Ollama model lifecycle |
| Snapshot | `NewSQLiteSnapshotStore` / `SnapshotLoadOrEmpty` |
| File and text editing | `FileWriteAtomic` / `TextEditParse` / `TextEditApply` / `TextEditValidateAtPath` |
| Export | `ExportFormats` / `Export` / `ExportAndSave` |
| YAML | `Duration` with duration-string and nanosecond-number parsing |
| Database initialization | `DBInitSysSchema` / `DBInitBizSchema` / `DBResetTables` / `DBUpVersion` |

 ## 当前用户身份：桌面端 / API 端

身份读取统一"ctx 优先、全局兜底"，一份服务代码两端通用：

```go
# 桌面端：单进程单用户，登录后写全局快照，业务调用不必传 ctx
morekit.SetCurrentUserInfo(&morekit.SysUserQuery{Id: userId})

# API 端：中间件按 JWT 把当前用户写进请求 ctx，并发请求互不串身份
c.Request = c.Request.WithContext(morekit.WithCurrentUser(c.Request.Context(), &morekit.SysUserQuery{Id: userId}))

# 服务内部：角色、权限、审计操作人一律按 ctx 取
u := morekit.CurrentUser(ctx)
opID := morekit.CurrentOperatorID(ctx)
```

`CurrentUser(ctx)` / `CurrentOperatorID(ctx)` 在 ctx 内无用户时回落到全局快照，旧调用不传 ctx 行为不变。
All public entry points are exposed by `pkg/morekit`; consumers do not import `internal` packages directly.

> 契约说明：`pkg/morekit` 的导出方法签名直接使用 `internal/kitrepository` / `internal/kitutility` 的模型类型，Wails 生成的 bindings 因此会引用 `internal/` 路径的包。**这些 `internal` 包路径视为对外契约的一部分**，非破坏性版本内不得改名或移动；确需调整时按破坏性版本发布。

 ## Project Layout
 ```
cmd/morekit              morekit CLI 入口（12 个子命令）
pkg/morekit              对外门面包（按 Area 拆分为 morekit_*.go）
pkg/unitTest             单元测试
internal/kitschema       内置 sys/biz 表 DDL（单一来源，编译期嵌入）
internal/kitdb           数据库抽象（sqlite / postgresql）
internal/kitrepository   泛型 BaseRepository + 14 个内置仓储 + 通用 CRUD 引擎（crud.go）
internal/...             其余领域实现包（全小写命名）
 ```

## 依赖边界

本仓是**框架无关的通用库**，不 import 任何 UI / Web 框架。wails 宿主胶水归 `more-empty` 模板仓；清理、日历、命令速查、系统面板这类业务归具体应用。

入库四条准入，缺一不进：

1. 不依赖任何 UI / Web 框架
2. 不承载业务语义
3. 至少两个真实消费方
4. 不引入只有部分消费者需要的重依赖

验收命令（应为空输出）：

```bash
go mod graph | grep -Ei 'wails|gin-gonic|gofiber|labstack'
```

## Deprecated API

已移除的历史重复别名：`FileReadJson` / `FileWriteJson`（用 `JsonRead` / `JsonWrite`）、`FileReadGob` / `FileWriteGob`（用 `GobRead` / `GobWrite`）、`FileUpload`（用 `FileUploadWithConfig`）。

语义有坑、已标注废弃但仍可用：`FileIsExist`（名字像"文件存在"，实际是"路径存在"，目录也返回 true → 用 `PathExists`）、`FolderIsExist(path, isClear)`（会**创建**目录并按 `isClear` **清空**内容 → 只判存在用 `DirExists`）。

## 变更记录

### v0.7.37 变更

一轮纯结构治理，**导出符号、注释形态（`/** … by:Leftyer dt:… */`）、宿主调用面零改动**；按 G0–G4 五笔功能提交 + 两笔收尾（style、docs）推进，全量门禁逐笔跑绿。

| 位置 | 变更 | 宿主影响 |
| ---- | ---- | ---- |
| `.gitattributes` | LF 固化规则从 `*.go` 扩到 `go.mod`/`go.sum`/`yml`/`yaml`/`md`/`ps1`/`sh` 并补自身，消除跨机 `LF will be replaced by CRLF` 噪音 | 无 |
| `internal/kitrepository/crud.go` | 六个 `EnrichInfo` 的操作人回填逻辑下沉为泛型 `enrichOperator[T]`（operator 取字段 + assign 写回 + 标签），删掉 `dedupNonEmpty` 转发；六个导出函数变一行转发 | 导出函数签名不变 |
| 建表语句 | `cmd` 与 `pkg/unitTest` 里三份手写 DDL 副本（14 + 9 + 5 表）删除，统一走 `kitschema.SQL()` + `kitschema.ScopeSys`/`ScopeBiz`；`cmd` 的 `kitRepo[T,D]` 改成 `kitrepository.IBaseRepository[T,D]` 类型别名，防接口方法集漂移 | 内部收敛，无 API 变化 |
| 单测播种 | `designer.sql` 的 `NOT NULL`/`UNIQUE` 比旧副本更严，补 `nextUserPhone()` 取号器与 `accountpwd` 播种值，不改回副本；`TestEditSysUserKeepsUnsetFields` 断言从写死号码改为跟随种子 | 只影响本仓测试 |
| 死代码与语法 | 删零引用常量 `actCodeUpload`（全仓仅定义处引用）；`morekit_seed.go` 的 `sort.Strings` 换 `slices.Sort`；`SqlQuote` 注释纠正为「导出场景字面量转义、禁止用于 WHERE 构建」（原注释称已被参数化取代，与实际调用方 `kitexport` 不符） | 无 |
| 服务门面样板 | 19 处 `func(items []*Dto) { XxxEnrichInfo(ctx, items) }` 闭包收口为 `enrichItems(ctx, XxxEnrichInfo)`；17 处查重样板收口为 `dupGuard`（新增/改键，13 处）与 `dupGuardSelf`（编辑排除自身，4 处），业务文案逐条原样保留、`校验list失败：` 文案单一来源 | 接口返回文案逐字不变 |
| 结果 | `go build`/`go vet`/`gofmt -s -l`/`go test`/`golangci-lint`/`check-sync.ps1` 全绿；19 宿主仓 `go build ./...` 回归通过（`gdfkit/build/ios` 因 `//go:build ios` 在 Windows 下无 `main`，属既有平台差异，两台机器一致）；累计 **7 笔提交 / 33 文件 +209 −479**（其中 G0–G4 为 31 文件 +182 −480，`24f1810` style 与 `d990b08` docs 为收尾） | 无破坏性变更 |

> 行数口径（`9772f8d` 树）：物理行 25,271 = 有效代码行 20,860 + 空行 2,505 + 注释行 1,906；非空行 22,766。引用规模时请标明口径，避免对不上。

### v0.7.38 变更

承接 v0.7.37 的结构治理，**导出符号、注释形态、宿主调用面依旧零改动**；三笔代码提交 + 一笔 docs 校准（共 4 笔），全量门禁逐笔跑绿。

| 位置 | 变更 | 宿主影响 |
| ---- | ---- | ---- |
| `pkg/morekit/morekit_sys_helper.go` | 新增泛型 `removeByQuery[T,D]`：按查询取列表 → 收主键 → `BatchRemove`，空列表不调删除；`clearRolePermisByActions`/`clearRolePermisByMenus`/`clearUserBindsByOrgs`/`clearUserBindsByUsers`/`clearRoleAssets` 五份内联副本各缩为一行调用（`clearRoleAssets` 由五段缩为两次调用） | 内部收敛，无 API 变化 |
| 服务层 `else` 收口 | 9 处 `return` 后接 `else`/`else if` 拆为顺序判断（`sys_category` 4、`sys_org` 2、`sys_user` 1、`kitfile.IsFolderExist` 1、`kitllm` 拉取进度帧 1），`BatchRemoveSysUser` 的 `rootSet` 与 `found` 两轮遍历合一 | 返回文案逐条不变 |
| `shell/go.mod` | 主模块依赖由 `v0.7.34` 对齐到 `v0.7.37`（落后两个版本），`GOWORK=off` 下 `go build`/`go vet` 通过 | 子模块构建与主模块同版 |
| 结果 | `go build`/`go vet`/`gofmt -s -l`/`go test`/`golangci-lint`/`check-sync.ps1` 全绿；19 宿主仓 `go build ./...` 回归通过（`gdfkit/build/ios` 同前，既有平台差异）；累计 **三笔代码提交 + 一笔 docs / 12 文件 +95 −109**（统计锚定发布点 `c52bbd8`） | 无破坏性变更 |

> 发布后收口（`c52bbd8` 之后、不改 `v0.7.38` 标签）：`shell/go.mod` 对齐当期 tag `v0.7.38`；`tools/check-sync.ps1` 补 `go mod tidy -diff` 盲区（五宿主 + `more-stocker` + `http`/`shell`，强制 `GOWORK=off`）并加 pwsh 7 fail-fast；`.workflow/ci.yml` 的 `shell` 步骤补 `gofmt` 与 `tidy -diff`；`more-stocker` 补 `.gitattributes` 强制 LF（此前是全生态唯一 CRLF 仓，`tidy -diff` 必红）。

### v0.7.36 变更

RBAC 引擎下沉 `internal/kitauthz`：判定逻辑与两级缓存搬进内部包，`pkg/morekit` 只留同名转发入口，**导出符号与注释形态零改动**，宿主无需修改。

| 位置 | 变更 | 宿主影响 |
| ---- | ---- | ---- |
| 新增 `internal/kitauthz` | `PermisItem`、`AdminRoleCodes`、`RootAccountType` 三个真源，加 `IsAdminRole`（精确匹配）/`IsProtectedRole`（去空格转小写）、`IsRootUser`、`IsRootRoles`、`PermisCacheTTL`/`InvalidatePermisCache`/`ItemsCached`、`PermisDictTTL`/`InvalidatePermisDict`/`LoadPermisDict`、`Items`、`ActCodeView`、`RequireRootOrSystem`、`PermisMatched`、`RequirePermis`、`HasPermis`、`RequireReadPermis`、`RequireActionCode` | 宿主不直接引用内部包，无感 |
| 门面转转发层 | `morekit_service_sys_role_permis.go` 的引擎块改为同名转发（`currentPermisItems`/`invalidatePermisCache`/`requirePermis`/`hasPermis`/`requireReadPermis`/`RequireRootOrSystem`/`requireRootOrSystem`/`RequireActionCode`/`InvalidatePermisDict`），`PermisItem` 变类型别名，`actCodeView` 指 `kitauthz.ActCodeView` | 调用点零改动，`PermisItem` 字段与方法不变 |
| 依赖解耦 | 内部包通过可注入的 `kitauthz.Logger` 与 `kitauthz.RoleIDs` 取日志与当前角色，门面 `init` 里注入，避免 `internal → pkg` 反向依赖 | 无 |
| 集合收口 | 删掉门面 `rootRoleCodes`，`isRoot` 改转发 `kitauthz.IsRootRoles`，`isRootUser` 转发 `kitauthz.IsRootUser`，`rootAccountType` 变 `kitauthz.RootAccountType` 别名，`EnsureRoleMenuGrants` 改用 `kitauthz.IsProtectedRole` | 判定口径（精确匹配 / 去空格转小写）逐项保持 |
| 门禁同步 | `tools/check-sync.ps1` 的「kit 无角色短路授权」断言路径改指 `internal/kitauthz/kitauthz.go` | 无 |
| 结果 | `go build`/`go vet`/`gofmt -s -l`/`go test`（`pkg/unitTest` 6.4s）/`golangci-lint`（0 issues）/`check-sync.ps1`（0 项失败）全绿；19 宿主仓 `go build ./...` 回归通过 | 无破坏性变更 |

### v0.7.35 变更

只做结构与口径收口，**未删除任何导出符号、未改任何注释形态**（`/** … by:Leftyer dt:… */` 与 `dt` 原值保留）。

| 位置 | 变更 | 宿主影响 |
| ---- | ---- | ---- |
| `pkg/morekit` 文件拆分 | 20 个混装文件按已有分区注释拆为 32 个单模块文件：`sys_role` → `sys_role` + `sys_role_permis`、`sys_user` → `sys_user` + `sys_user_org_role`、`biz_approval` → `biz_approval` + `_task` + `_record`、`biz_approval_flow` → `flow` + `flow_node`、`bootstrap` → `bootstrap` + `approval_switch` + `seed`、`sys_category` → `sys_category` + `sys_org`、`file` → `file` + `device`、`global_service` → `global_service` + `sys_helper`、`morekit.go` → 核心 + `api_reply` + `version` | 包路径与导出符号不变，仅文件位置变化，宿主无需改动 |
| 常量单一来源 | `kitrepository` 导出 `MaxPageSize` / `MsgQueryOK` / `ColCTime` 作为唯一真源，门面常量与动态表分页（`categoryMaxPageSize`）全部改为引用 | 值不变（`500` / `查询成功` / `ctime`），宿主无需改动 |
| 失败结果收口 | 门面里直接写的 `kitutility.APIResult{Code: 0, …}` 统一改走 `fail(…)`；`DBUpVersion` 改用 `Now()`，不再重复 `time.Now().Format(TimeLayout)` | 行为等价 |
| 去重收口 | 新增泛型 `kitutility.UniqueNonEmpty[T comparable]`，`kitrepository.dedupNonEmpty` 转调它，语义（丢空串、保首次顺序、预分配）逐项对齐 | 内部实现，无 API 变化 |
| 单测文件归一 | `pkg/unitTest` 下 19 个驼峰文件改为全小写下划线并去掉 `morekit_` 前缀（`morekit_DB_test.go` → `db_test.go`），文件头注释同步新名 | 只改文件名，测试函数名与用例不变 |
| 用量审计入仓 | 新增 `tools/audit-usage.ps1`：按「宿主 Go / 宿主前端 TS / more-api 路由注册 / `cmd` 示例 / `pkg/unitTest`」五源统计全部 1018 个导出符号，产出 `report/more-kit-usage-audit.md` | 只读工具，删符号前先在本地跑一遍 |
| 结果 | 审计结论：路由在用 116、宿主 Go 在用 221、前端绑定在用 60、单测在用 492、示例在用 4、宿主零引用 125；其中 122 个宿主零引用符号在本仓内部仍有实现级调用，真正「宿主与本仓双零」只有 2 个作者保留的门面函数 | 本轮不删任何符号，故无破坏性变更 |

### v0.7.34 变更

跨 v0.6.5 之后的 122 个提交：拆出 http / shell 两个子模块、PG 双连接（后续已删除，库口径回归一仓一库）、种子与授权收口、跨仓门禁入仓。

| 位置 | 变更 | 宿主影响 |
| ---- | ---- | ---- |
| 模块路径 | 主模块迁至 `github.com/Leftyer/more-kit`，新增子模块 `github.com/Leftyer/more-kit/http`（引擎装配、CORS、SPA 回落、开关门禁、优雅关闭）与 `github.com/Leftyer/more-kit/shell`（桌面壳装配、静态托管回落、标准服务清单） | `go.mod` 的 `require` 与 import 前缀全部改写；wails / gin 只留在子模块，主模块回到框架无关 |
| `BootstrapConfig` | 曾加入 `PublicConnStr` / `BizConnStr` 与 `PublicDBPassword` 的双库接入；全仓无人使用，已整体删除，连接串字段收敛为 `ConnStr`，公共库常量、`BizDB`、`InitBizData`、公共表搬迁一并移除 | 库名固定取 `domains.ProductName`，一仓一库；PG 模式只填 `DBType=postgresql` + `ConnStr` |
| 种子 | `SeedSysData` / `SeedApprovalMenus` / `SeedModuleReset` / `SeedModuleResetWith` / `SeedSpecs` 下沉到本仓，宿主可合并自有种子并保留产品名 | 宿主自带的种子副本可删，改调本仓入口 |
| 表结构 | 新增 `DBInitSysSchema`，`SchemaVersion` 写入 `sys_schema_version`，启动校验不一致直接拒绝启动 | 老库升级前需重建或迁移，否则起不来 |
| 审批 | `ManBizApprovalService` 服务族落地；审批开关运行期生效，`SyncApprovalMenus` 同步菜单与授权 | 关闭审批开关不再残留审批菜单与授权 |
| 系统域 | `ManSysOrgService`、`ManSysRoleService`、`ManSysRolePermisService`（角色权限整体替换）、`ManExportService` 补 `ExportFormats` | 角色权限按整体替换调用，增量写法需改 |
| 授权 | 默认拒绝；`WithCurrentUser` 取请求身份、`SystemContext` 走系统身份，二者不互相继承；`RequireActionCode` 判资源域动作；`UserId()` 统一取身份；审计日志增改收口并给删除加保留窗口与 root 闸门 | 无角色账号不再继承全量授权；匿名注册与系统调用读不到登录快照 |
| 头像 | `GetAvatar` 读前校验用户存在，新增 `AvatarMaxBytes`（2 MB）收敛单图上限 | 按文件名探测任意 UUID 的请求开始被拒 |
| 门禁 | `tools/check-sync.ps1` 入仓：五宿主关键不变量 + 十一库薄壳契约 + `golangci-lint`；`.workflow/ci.yml` 跑 gofmt / build / vet / test | 提交前在本地工作区跑一遍总闸 |

已删除 10 个零引用导出（excel / db / file / grpc 域），仍用旧名的宿主需改；`pkg/morekit` 由 32 个按 Area 平铺的文件合并为 20 个，其余导出符号与语义不变。

### v0.6.5 变更

新增请求级当前用户，修掉 API 多并发串身份。

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitrepository` 当前用户 | 只有进程级全局快照 `atomic.Pointer[SysUserQuery]`，桌面端单用户无碍，gin 这类并发宿主里 A 的请求会读到 B 的身份，权限校验与审计操作人一起串 | 新增 `WithCurrentUser(ctx,u)` / `CurrentUser(ctx)`，读身份统一"ctx 优先、全局兜底"，桌面端不写 ctx 行为不变 |
| `CurrentOperatorID` | 只能读全局快照，调用方没法把请求身份显式传进来 | 改为变参 `CurrentOperatorID(ctx ...context.Context)`，旧的无参调用照样编译 |
| 权限与审计取身份 | `requirePermis`、`currentRoleIDs`、审批与日志记录的 `CurrentOperatorID()` 都读全局，ctx 里有用户也用不上 | 13 处调用改传 `ctx`，角色读取与 `sys_role_permis` 校验改 `CurrentUser(ctx)` |
### v0.5.0 变更

定位收敛：本仓是框架无关的通用库，UI 框架胶水不再进本仓；同时修 4 处正确性缺陷。

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `pkg/kitwails`（整包删除） | wails 胶水留在主模块，`go.mod` 硬带 `wails/v3` 与 4 个 indirect；任何非 UI 宿主（gin / CLI）只要 `go mod tidy` 就会被拖进来 | 目录删除，胶水回归 wails 模板仓 `more-empty`；`go.mod` 同步清掉 `wails/v3`、`coder/websocket`、`ebitengine/purego`、`godbus/dbus` |
| `SyncCurrentUserInfo` | 只判 `Id` 非空、不校验是否当前登录用户，前端传任意 id 即可把全局当前用户切成他人；返回体还带 `AccountPwd`（bcrypt 哈希），是仓储层唯一漏掉 `CleanSysUserPwd` 的出口 | 已建快照时要求 `current.Id == model.Id`（首次登录快照为空必须放行，否则登录后建不了快照）；返回前清口令 |
| `EditSysCategory` | 全字段 UPDATE，调用方只传部分字段时 `CategoryType` / `CategoryStatus` 被 0 覆盖，菜单授权永久失效 | 类型与状态没有 0 语义，`<=0` 时回填旧值；`SortOrder=0`（排首位）与 `ParentId=""`（移到顶级）属合法语义，不回填 |
| `BaseRepository.BatchRemove` | 每 400 条独立提交，中途失败时前面已软删，留下半截删除 | 整批包 `kitdb.Transact`，任一分片失败整体回滚 |
| `kitutility.ToString` | 缺 `case []byte`，DB 扫出的字节走 `%v` 变 `[104 101 …]`，污染 CSV / SQL 导出 | 补 `case []byte: return string(x)` |

依赖面验收：`go mod graph` 与 `go list -deps ./pkg/morekit` 均无 `wails`；直接依赖收敛为 pgx / copier / gopsutil / sqlcipher / excelize / yaml / x-crypto / x-text / grpc。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.61 变更

系统字典（KV）域 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `AddSysDict` / `EditSysDict` | 键与值只判 `==""`：`"LASTESTVERSION "` 这类带空格键能落库，启动期按字面量读就永远读不到；值填全空格等于把配置清空，版本提示与产品名一起变空白 | 键统一 `TrimSpace` 后判空（查重与落库都用去空白值），值只判全空白、不去掉合法内容里的空格 |
| `RemoveSysDict` | 启动期保留键（`LASTESTVERSION`、`PRODUCTNAME`）能被随手删掉，删完版本检查读不到版本、系统信息读不到产品名，只能靠手工补库 | 单删先取记录，命中保留键直接拒绝并给出键名 |
| `BatchRemoveSysDict` | 批量删除不看键名，勾选一整页连保留键一起清 | 按 `IdIn` 查询后剔掉保留键，剔除数与入参不一致时消息注明"已跳过"，全为保留键则整体拒绝 |
| `EditSysDict` | 保留键可以改名成任意拼写：改名后再也无从追踪，且改名后就能按普通键删除 | 旧键是保留键时禁止改 `Dickey`（改值照常允许） |

新增 `pkg/unitTest/morekit_Service_DictReserve_test.go` 3 例（带空格键去空白后可按无空格键查到、纯空格键与纯空格值均被拒、保留键单删被拒而批删跳过且全保留时整体拒绝、保留键改名被拒而改值与普通键改名照常）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.60 变更

权限位（操作点）域 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `AddSysAction` / `EditSysAction` | 操作编码、名称只判 `==""`，`" add "` 能落库并绕开同组查重，前端按编码取权限位时对不上 | 两者统一 `TrimSpace` 后判空（查重与落库都用去空白后的值） |
| `EditSysAction` | 新增时按同组最大值 ×2 递推避免撞位，但编辑允许宿主直传任意 `BitFlag`：把两个操作改成同一个位后，授权矩阵里勾一个等于勾两个 | 权限位真正变化时按（资源类型, 分组类型）查同组，撞位直接拒绝并指出被谁占用；只改名称不触发 |
| `GetSysActionGrouped` | 无数据时 `var groups []*groupItem` 是 nil，JSON 序列化成 `null`，宿主 TS 侧对结果直接 `map` 会抛异常 | 初始化成空切片，空库返回 `[]` |

新增 `pkg/unitTest/morekit_Service_ActionBit_test.go` 3 例（空白编码被拒 + 带空格编码去空白后仍按重复拦下、同组权限位撞车被拒而空闲位可保存、空库返回非 nil 空切片）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.59 变更

登录与改密、头像落盘 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `LoginAsync` | 账号/手机号/工号都参与等值查询，输入框粘贴带首尾空格时查不到人，前端只看到"账号或密码错误"，用户完全无从排查 | 三个标识统一 `TrimSpace` 后再判空与查询（密码不去空白，避免改掉合法口令） |
| `UpPwd` | 新密码只判 `==""`：`"   "` 全空格能当新密码，改完自己按任何输入都登不进 | `TrimSpace` 后为空直接拒绝，提示"新密码不能全为空白字符" |
| `UpAvatar` | `os.WriteFile` 直接覆盖头像文件，`GetAvatar` 随时可能读到写了一半的图片，base64 出去就是破图 | 改走 `kitfile.WriteAtomic` 原子替换 |

新增 `pkg/unitTest/morekit_Service_LoginTrim_test.go` 3 例（带空白账号可登录、纯空格账号报空、全空格新密码被拒、头像目录只留成品文件且内容一致）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.58 变更

账号域 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `AddSysUser` / `EditSysUser` | 账号、手机号只判 `==""`：`"  admin  "` 能注册成功，登录时按去空白账号查不到；手机号带空格也直接落库 | 两者统一 `TrimSpace` 后判空并落库（`EditSysUser` 只改账号与手机号分支） |
| `EditSysUser` | 保留账号（`accounttype=1` 或 UUID 白名单）只挡删除，不挡改类型：把 `accounttype` 改成 2 后 `isRootUser` 判定失效，超管账号随即可以删掉 | 编辑前判定旧记录是否保留账号，是则 `accounttype` 变更直接拒绝；类型不变（含前端整行回传 `1`）放行 |
| `BatchRemoveSysUser` | `BatchRemove` 不比对影响行数，入参混进已删/不存在的 id 时照样返回"批量删除成功"，前端只能靠刷新列表自己发现 | 先按 `IdIn` 查询结果核对，缺失则整体拒绝并报"有 N 个用户不存在或已删除"，一条都不删 |

新增 `pkg/unitTest/morekit_Service_UserBlank_test.go` 4 例（空白账号/手机号被拒、首尾空白去掉后可按干净账号查到、超管降级被拒而类型不变放行、批量删除含不存在 id 时整体拒绝且不误删）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.57 变更

动态表排序与保留列大小写 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `GetCategoryDataList` | 只按 `ctime DESC` 排序，而 `ctime` 只到秒：一次导入/批量新增的几十行时间戳完全相同，翻页时同秒行的先后由存储引擎自由决定，第 2 页会看到第 1 页的行、也会漏行 | 排序补次序键 `ORDER BY ctime DESC, id DESC`（uuidv7 单调），翻页结果稳定 |
| `addCategoryDataWithDB` / `ensureCategoryTableWithDB` | 保留列判定区分大小写：宿主回传 `"ID"`/`"Workspace"` 时既不在 `known` 里，又会与建表语句里的 `"id"`/`"workspace"` 撞名，`CREATE TABLE` 直接报 duplicate column；不撞名的变体则会把宿主值插进主键 | 写入口先 `stripCategoryReserved` 剔掉大小写变体（工区仍以入参 `workspace` 为准），建表时 `known` 判定统一转小写 |
| `normalizeCategoryRows` | JSON 导入只跳过小写 `id/ctime/utime/isdeleted/remark`：宿主把列表导出的整行（含 `workspace`）再导入时直接报"字段与当前模板不匹配"，导出→导入闭环走不通 | 保留列判定改 `categoryReservedColumns` 大小写不敏感匹配，`remark` 用 `EqualFold`，`workspace` 一并跳过 |

新增 `pkg/unitTest/morekit_CategoryOrder_test.go` 3 例（同秒 5 行逐页翻不重复、宿主传 `ID`/`Workspace` 时新增成功且 id 不被覆盖、带 `workspace`/`id` 的导出 JSON 可原样再导入）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.56 变更

空白入参、空根遍历与保留角色 4 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `AddSysOrg` / `EditSysOrg` / `AddSysCategory` / `EditSysCategory` / `AddSysRole` / `EditSysRole` | 入参只判 `==""`，`"   "` 全空格照样通过：组织名/分类标题落库成空白行，列表里看得见却搜不到；Tag 带空格后与授权过滤、宿主前端常量都对不上 | 入口统一 `strings.TrimSpace` 后校验，去空白后的值直接落库 |
| `GetDescendantOrgIds` | 根 id 为空时被当成"父级为空"，返回 `[""]` 外加整片森林的所有组织；宿主拿它做数据权限范围时会把无关组织全放进去 | 空根（含纯空格）直接返回空列表，不查库 |
| `EditSysRole` | 保留角色（`super_admin`/`admin`/`root`）只挡删除，不挡改 `rolecode`：把编码改成普通值后 `rootRoleCode` 判定失效，管理员角色随即可以删掉 | 编辑前判定旧角色是否为保留角色，是则 `rolecode` 变更直接拒绝；仅改名放行 |

新增 `pkg/unitTest/morekit_Service_BlankAndDesc_test.go` 5 例（空白组织编码/名称被拒、编辑时首尾空白被去掉后落库、空白分类名/图标/标识分别被拒、空根后代遍历返回空列表、保留角色改编码被拒而仅改名放行）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿。

 ### v0.4.55 变更

模板落盘与 SQLite 连接串 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kittemplate.LoadTpl` | `os.WriteFile` 直接覆盖：渲染/写盘中途失败会留下半截产物；输出目录不存在时只报"打开文件失败"；两个路径都空时错误信息还是 `ParseFiles` 的原话 | 空路径前置校验，`MkdirAll` 按需建输出目录，写入改走 `kitfile.WriteAtomic` 原子替换 |
| `kitdb.openSQLite`（`buildDsn`） | DSN 只有 `_journal_mode=WAL`，WAL 下多连接的第二个写者立刻报 `database is locked`，没有任何等待窗口 | 两条分支统一追加 `_busy_timeout=5000` |
| `kitdb.openSQLite`（路径校验与兜底） | 驱动按第一个 `?` 切 DSN，目录里带 `?`/`#` 会静默连到另一个库文件；目录建不出来时（程序装在 `Program Files`、当前目录只读）启动直接失败 | 路径含 `?`/`#` 直接报错；`MkdirAll` 失败回落 `os.UserConfigDir()/morekit/data`，两处都失败才报错并把两条原因一起带上 |

新增 `internal/kittemplate/kittemplate_test.go` 3 例（自动建多级目录并写入、渲染失败时旧文件保持原样、空路径报"不能为空"）、`internal/kitdb/sqlite_dsn_test.go` 3 例（明文/加密 DSN 都带 `busy_timeout` 且口令不以明文出现、含 `?`/`#` 的目录被拒、兜底目录落在 `morekit/data`）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十二个包全绿（新增 `internal/kittemplate` 测试包）。

 ### v0.4.54 变更

gRPC 服务端、Go 安装目录与 YAML 时长 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitgrpc.NewServer` | 挂的一元/流拦截器都是恒等函数（原样转调 handler），与 `grpc.NewServer()` 默认行为完全一致，只多两次调用与一层死代码 | 直接 `return grpc.NewServer()`；需要拦截器时宿主自行 `grpc.NewServer(...)` 传入，导出签名不变 |
| `kitlang.GoInstallCandidates` | Windows 只查 `LOCALAPPDATA` 与 `ProgramFiles`，32 位安装器落盘的 `Program Files (x86)\Go` 被漏掉（与 v0.4.14 修 Ollama 的 `ProgramFiles(x86)` 是同一类缺口） | 三个环境变量统一 `TrimSpace` 后按序拼接，补上 `ProgramFiles(x86)` |
| `kityaml.Duration.UnmarshalYAML` | 非标量节点（写成 `timeout:\n  value: 5m`）时 `value.Value` 是空串，走整数解码也失败，报错只说 `invalid duration ""`，看不出是结构写错了 | 先判 `Kind`：非标量直接报"duration 需要标量…实际是映射/序列"，`!!null` 归零，别名节点跟到 `Alias` 再解析；整数分支报错改成"既不是 5m 这类时长，也不是纳秒整数" |

新增 `internal/kityaml/kityaml_test.go` 4 例（`5m`/`1h30m`/纳秒整数、`null` 归零、映射节点报错且不写值、非法字符串报错）、`internal/kitlang/kitlang_test.go` 2 例（候选路径不以分隔符起头且文件名正确、Windows 三个环境变量齐备时给出含 `Program Files (x86)` 的 3 个候选）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 十一个包全绿（新增 `internal/kitlang`、`internal/kityaml` 两个测试包）。

 ### v0.4.53 变更

批量映射空指针与设备信息 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitmapper.MapperBatch` | 整批快路径的剥指针循环写成 `for Kind()==Pointer && !IsNil()`，元素是 nil 指针时循环直接退出、`srcVal` 仍是 Ptr，随后 `applyPlan` 里的 `FieldByIndex` 对 Ptr 取值直接 panic；单条 `MapperSingle` 有 nil 守卫，批量没有 | 快路径先单独判 nil 指针并 `continue`（该位置保持目标零值），剥指针循环简化为 `for Kind()==Pointer`，与单条行为对齐 |
| `kitdevice.GetDeviceInfo` / `GetDeviceId` | `HostID` 为空时整个 `InfoStat` 被丢弃，主机名、平台等字段一起变空；容器/精简系统上 `HostID` 常为空 → 设备标识恒为空串，依赖它的授权绑定失效 | `GetDeviceInfo` 只要 `host.Info()` 成功就返回；`GetDeviceId` 在 `HostID` 为空时回退为"主机名 + 去重 MAC"的 SHA256 前 16 字节十六进制，两者都取不到才返回空 |
| `kitdevice.GetIPList` / `GetMACList` | 同一 IP 会同时挂在多张网卡（Docker/WSL/Hyper-V），虚拟网卡也共享同一 MAC，列表直接下发前端会看到重复项 | 抽出 `uniqueNonEmpty`，剔空串并按首次出现顺序去重 |

新增 `internal/kitmapper/mapper_nil_test.go` 2 例（批量含 nil 元素不 panic 且该位零值、首末元素映射正确；单条 nil 入参返回零值）、`internal/kitdevice/kitdevice_test.go` 3 例（去重顺序与空输入、IP/MAC 列表无重复项、设备标识多次取值一致）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 九个包全绿（新增 `internal/kitdevice` 测试包）。

 ### v0.4.52 变更

RSA 密钥格式与 Argon2 变体 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `RsaSign` | 只按 PKCS1 解析私钥：`RsaDecrypt` 早在 v0.4.20 就补了 PKCS8 回退，签名这边没跟上，`openssl genpkey` 生成的私钥能解密却签不了名 | 抽出 `parseRsaPrivateKey`（PKCS1 → PKCS8 回退），`RsaSign` 与 `RsaDecrypt` 共用 |
| `RsaEncrypt` / `RsaVerify` | 只认 PKIX(SPKI) 公钥，`openssl rsa -RSAPublicKey_out` 产出的 `RSA PUBLIC KEY` 块直接报"解析 RSA 公钥" | 抽出 `parseRsaPublicKey`（PKIX 失败回退 PKCS1），加密与验签共用；错误信息仍指向 PKIX 失败原因 |
| `Argon2idVerify` | 不校验算法标识，`$argon2i$`/`$argon2d$` 的哈希被当 argon2id 校验，算出必然不等，最后只表现为"密码错误"，排查无从下手 | 先校验 `argon2id` 与 `v=19`，不符直接返回 `unsupported argon2 variant` |

新增 `internal/kitencryption/kitencryption_test.go` 3 例：PKCS8 私钥能签名、验签、解密；PKCS1 公钥块能加密与验签（PKIX 公钥结果一致）；argon2id 正常哈希通过、把标识改成 `argon2i` 后返回变体错误。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 八个包全绿（新增 `internal/kitencryption` 测试包）。

 ### v0.4.51 变更

Ollama 流式对话 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `ollamaChunk` | 结构体没有 `thinking` 字段：v0.4.14 让 `think=true` 能放行，但思考内容回来后被直接丢掉，`ChatResult.Reasoning` 永远为空，思考型模型的前端折叠区空白 | 补 `Thinking` 字段，非空时推 `reasoning` 帧（与正文分离，前端可折叠） |
| `chatStreamOllama` 收尾 | 连接正常关闭但始终没收到 `done` 帧时直接返回裸 `io.ErrUnexpectedEOF`，`Chat` 调用方拿到半截回答 + 一个看不出是哪个模型的错误 | 包装成"Ollama 响应流提前结束（模型 x 未返回 done 帧）" |
| 帧类型字面量 | `tool_call` 在 Ollama 与 OpenAI 两处都写裸字符串，`Frame` 注释声明的五种类型里它唯独没有常量，改名时容易漏 | 新增 `frameToolCall`，两处改用常量（值不变） |

新增 `internal/kitllm/kitllm_chat_ollama_test.go` 2 例：`think=true` 时 `message.thinking` 作为独立 `reasoning` 帧推出且正文帧不混入、只有半截内容没有 `done` 时错误里带模型名与 `done` 提示。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.50 变更

模型库抓取与删除 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `GetOnlineModels` | `keyword`/`sortBy`/`page` 直接 `Sprintf` 拼进查询串：关键字里带空格、`&`、中文时查询被拆坏（`qwen 2.5&x=1` 会被服务端当成两个参数） | 改用 `url.Values["page"]` + 按需 `Set("q"/"sort")` 再 `Encode()`；空关键字/空排序不再发 `q=&sort=` 这类空参 |
| `DeleteModel` | 只判 `StatusCode != 200`：删不存在的模型时 Ollama 回 200 + `{"error":"model 'x' not found"}`，调用方以为删成功，模型列表刷新又出现 | 读 body 的 `error` 字段并透出原文；空模型名不再发请求；文案从"卸载失败"改成"删除模型 x 失败" |
| `PullModel` | 扫流中断（断网、ctx 取消）时直接返回 `scanner.Err()`，错误串只有 `context canceled`，无法判断是哪个模型 | 包装成"拉取模型 x 中断: …" |

顺带把 `ollamaBaseURL` / `ollamaInstallURL` 从 `const` 改为包级 `var`，测试可以指到本地桩服务（对外不可见，宿主无感）。

新增 `internal/kitllm/kitllm_online_test.go` 3 例：关键字 `qwen 2.5&x=1` 原样传到服务端且 `page=3`/`sort=popular` 不丢、删除接口 200 + error 帧报错、空模型名直接拒绝。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.49 变更

模型列表与卸载 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `UnloadOllamaModel` | 只判 HTTP 状态码：Ollama 卸载不存在的模型会回 **200 + `{"error":"model 'x' not found"}`**，调用方以为卸载成功，界面继续显示"已加载" | 读 body 的 `error` 字段，非空即当失败返回 |
| `ListModels`（ollama 分支） | 同类问题：`/api/tags` 出错也回 200，错误在 body；且失败文案只有 `tags: http 500`，看不出是哪个服务 | 解析 `error` 帧并透出原文；文案改为"查询 Ollama 模型列表失败：…" |
| `ListModels`（云端分支） | 地址判定用 `Contains("/v1/")`，`https://x/v1` 之外的奇怪写法会拼出 `/v1/v1/models`；空 `baseURL` 直接落到 URL 解析报错，提示难懂 | 先 `TrimSpace`+`TrimRight` 归一，空地址直接报"模型服务地址不能为空"，只按 `HasSuffix("/v1")` 判断是否再补 `/v1` |

新增 `internal/kitllm/kitllm_list_test.go` 4 例：Ollama 200 + error 帧被透出、空地址被拒、`baseURL=…/v1/` 时请求路径恰为 `/v1/models` 且带 `Bearer` 鉴权头、卸载接口 200 + error 帧报错。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.48 变更

文件工具 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `SafeFileName` | 不清控制字符（`报告\x00.txt` 这类名字落盘被 Win32 判非法），也不限长度：导出名取到 300 字标题时，整段被文件系统拒掉，用户只看到"保存失败" | 先 `strings.Map` 抹掉 `<0x20` 与 `0x7f`；超过 `safeNameMaxRunes = 100` 时按扩展名保留后缀、只截主体（扩展名本身超长则整段丢弃，避免截出 `xxx.tx` 残尾） |
| `IsTextFile` | 白名单缺 `.md` / `.txt` / `.log` / `.csv` / `.bat` / `.ps1` / `.mod` 等，项目里的 `README.md` 被 `ReadProjectTextFile` 判成"目标文件类型或大小不受支持"，改文档直接被拦 | 补齐文档、脚本、账表类扩展名；另外把 `.gitignore` / `.npmrc` / `.editorconfig` 这类无扩展名点文件也认作文本 |
| `CopyFolder` | `filepath.Walk` 用 `Lstat`，符号链接落到 `default` 分支被 `CopyFileBuffered` 打开复制：链接指向项目外时等于把外部文件整份搬进目标目录 | 命中 `os.ModeSymlink` 直接跳过 |

新增 `pkg/unitTest/morekit_FileText_test.go` 3 例：300 字标题截到 100 字内且 `.txt` 后缀完整、`报告\x00告` 一类的控制字符被清成 `报告.txt`、`README.md`/`notes.txt`/`build.ps1`/`.gitignore`/`.npmrc`/`go.mod` 均判为文本而 `app.exe` 判否。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.47 变更

动态分类表写入 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `EditCategoryData` | 宿主习惯把列表接口返回的整行原样回传，`id`/`ctime`/`isdeleted`/`workspace` 被当业务字段拼进 `SET`：`ctime` 被改成旧值会打乱默认倒序，`isdeleted` 被写成 1 等于编辑一次自己删了，`id` 被改则后续按 id 删改全部落空 | 新增 `categoryReservedColumns` 与 `stripCategoryReserved`，SET 前剔掉五个保留列；剔完为空直接拒"没有可更新的字段"（原来会拼出空 `SET` 报语法错） |
| `addCategoryDataWithDB` | 直接往调用方传入的 `map` 里塞 `workspace`/`id`/`ctime`/`utime`/`isdeleted`：宿主复用同一个 map 循环新增时，第二轮带着上一轮的 id 进来 | 先 `maps.Copy` 出副本再写，入参 map 全程只读 |
| `ImportCategoryData` | 整文件 `os.ReadFile` 读进内存再解析，没有体积上限，几百 MB 的表格能把进程拖死 | 新增 `categoryImportMaxBytes = 32<<20`，先 `Stat` 后读，超限提示"导入文件不能超过 32 MB" |

新增 `pkg/unitTest/morekit_CategoryEdit_test.go` 2 例：整行回传里塞入 `id=hacked-id`、`ctime=1999-…`、`isdeleted=1` 后业务字段照改、三个保留列原值不动；`AddCategoryData` 前后调用方 map 长度与内容完全不变。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.46 变更

启动期读取助手 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `GetSysDictValue` | 空 `key` 时 `dickey` 过滤条件被跳过，`GetSingle` 退化成"取表里任意一行"，宿主把无关字典值当成配置读进启动参数 | 空键直接返回"字典键不能为空" |
| `GetSysCategoryListByType` | `categoryType=0` 时 `Int` 条件同样被跳过，整棵分类树（模块 + 功能页 + 设置子项）被当作某一类型返回，宿主按树装配菜单会串台 | 非正整数直接返回"分类类型必须为正整数" |
| 门面 `morekit.ErrDBUnavailable` | v0.4.40 给仓储加了该哨兵，但门面没转出，宿主只能 `err.Error()` 字符串比对 | 与其余四个哨兵一起导出，宿主可直接 `errors.Is(err, morekit.ErrDBUnavailable)` |

新增 `pkg/unitTest/morekit_SysHelper_test.go` 3 例：空字典键被拒、零值分类类型被拒、`morekit.ErrDBUnavailable` 与仓储内部哨兵是同一对象（`errors.Is` 成立）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.45 变更

账号与授权唯一性 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `EditSysUser` | 改账号名不查重（`AddSysUser` 查、其余各域 `Edit*` 都查，唯独这里没有）：两个账号可以改成同名，登录按 `accountno` 取 `GetSingle` 只命中其中一条，另一条口令永远对不上，用户只会看到"账号或密码错误" | 保存前按 `accountno` 查一遍，**排除自身**（`u.Id != dto.Id`），撞到别人直接拒绝"账号已存在，请更换后重试" |
| `AddSysRolePermis` | 同一角色同一菜单同一操作可以插多条，权限计数器与勾选回显都按行数算，重复行等于双份授权 | 先按 `roleid` 取回该角色全部授权再比对 `menuid|actionid`（`actionid` 可为空串表示模块占位行，空串过滤条件会被 `Str` 跳过，不能下推到 WHERE），重复即拒 |
| `BatchAddSysRolePermis` | 整批直接进事务插入：批内重复行、库里已有的授权都会插进去，前端"全选保存"按一次就多一层重复 | 一次 `RoleIdIn` 取回涉及角色的既有授权建 `roleid|menuid|actionid` 集合，批内重复与库内已有统一跳过；返回"批量新增成功，共 N 条" |

新增 `pkg/unitTest/morekit_AccountPermis_test.go` 4 例：改成别人的账号名被拒且文案点明"账号已存在"、账号名保持自身原值可正常保存且其余字段落库、同角色同菜单同操作第二次新增被拒且库里仍只有 1 条、批量提交"库内已有 + 1 条新增 + 1 条批内重复"只落 1 条并回传"共 1 条"。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.44 变更

账号生命周期兜底 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `UpAvatar` | 不限体积：宿主传几十 MB 原图也照收，`GetAvatar` 再把整张图 base64 塞进接口返回，界面直接卡住 | 新增 `avatarMaxBytes = 4<<20`，超限直接拒绝并提示"头像文件不能超过 4 MB" |
| `UpPwd` | 不校验新旧密码是否相同，白算一次 bcrypt 还把同一份哈希重写回库 | 原密码校验通过后加一条`新密码不能与原密码相同` |
| `getOrgListByUserId` | 组织列表来自 map 遍历，顺序随机：同一份数据每次刷新下拉框顺序都在跳 | 组装后按组织 id 排序，`GetUserOrgList` / `SyncCurrentUserInfo` / 登录回填统一拿到稳定顺序 |

新增 `pkg/unitTest/morekit_Iam_test.go` 4 例：4MB+1 字节头像被拒且文案点明上限、正常头像落盘后 `Avatar` 回填为 `/Avatar/<id>.png`（大小写扩展名归一）、新旧密码相同被拒、三个组织的用户在连续 5 次查询里顺序完全一致。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.43 变更

动态分类数据 3 处（含一条虚构表删除恒失败的硬伤）：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `RemoveCategoryData` | UPDATE 写成 `SET isdeleted = 1, utime = $N … WHERE id IN ($1…)`，`$N` 在语句里**先于** `$1` 出现。SQLite 驱动按参数出现顺序绑定，参数整体错位后 WHERE 实际拿时间串比 id，**一次都命中不了**，删除永远返回"删除未生效，请刷新列表后重试" | 重新编号：`utime = $1`、id 从 `$2` 起顺延、工区条件放最后；校验查询与更新查询各用一套独立编号 |
| 同上 | 前端多选可能带重复 id，用去重前长度比 `COUNT(*)`，永远对不上 | 入口按去重后的 id 列表再比可见行数 |
| `EditCategoryData` | 只发 UPDATE 不看影响行数：id 不存在、已软删、或不在当前工区时静默返回"编辑成功"，宿主以为改成功了 | WHERE 补 `isdeleted = 0`，`RowsAffected == 0` 直接返回"当前记录不存在或已删除" |
| `GetCategoryDataList` | `pageSize` 只处理 `<=0`，没有上限，宿主传 10 万就真的 `LIMIT 100000` | 新增 `categoryMaxPageSize = 500` 封顶 |

`kitdb.Placeholders` 的注释补上驱动绑定规则（`$N` 必须由小到大在语句里出现），避免再写出同类错位 SQL。新增 `pkg/unitTest/morekit_CategoryData_test.go` 4 例与 `morekit_CategoryDelete_test.go` 2 例：超大 `pageSize` 实测每页 500 条、编辑不存在记录失败、编辑已删记录失败、重复 id 去重后删除成功、单行删除真的把 `isdeleted` 置 1 且只剩 1 行可见、工区不匹配时不动数据。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.42 变更

审计标题与权限位兜底 2 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `AddSysLog` / `EditSysLog` | v0.4.40 只让包级 `Log()` 截断标题，宿主直接调 `AddSysLog`/`EditSysLog` 传长标题时原样落库，PG 的 `varchar(32)` 会让整条日志写入失败（审计直接丢） | 抽出 `clipLogTitle`，`Log` / `AddSysLog` / `EditSysLog` 三处共用，按字符截到 32 字 |
| `AddSysAction` / `EditSysAction` | 权限位按同组最大值乘 2 递推，没有任何上限：同组累计到 `1<<30` 之后再新增，`*2` 溢出成负数或被 `max(1, …)` 拉回 1，新操作与既有位撞车，授权矩阵从此判错 | 新增 `maxActionBit = 1<<30`；同组已有位到顶时拒绝新增并提示换分组；`EditSysAction` 对宿主直传的 `BitFlag` 也做 1 ~ `maxActionBit` 区间校验 |

新增 `pkg/unitTest/morekit_LogAction_test.go` 4 例：`AddSysLog` 传 50 字标题落库为 32 字、`EditSysLog` 补录长标题同样截断到 32 字、同组已有 `1<<30` 位时新增被拒且文案点明上限、`EditSysAction` 传负位被拒。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.41 变更

审批节点配置自洽 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `SaveApprovalFlow` / `AddBizApprovalFlowNode` | 只校验"组织与人员不能同时为空"，不看 `approver_type`：审批方式选了 1（组织）却只填人员、选了 3（混合）却只填一侧，照样保存成功，到 `ResolveApprovers` 才解析不出审批人 | 抽出 `checkApprovalNode`，按 1 组织 / 2 人员 / 3 混合 / 0 历史（两侧都取）分别要求对应侧 id 非空，保存与新增共用同一口径；新保存的审批节点仍禁止 `approver_type=0`，该值只留给历史数据 |
| `EditBizApprovalFlowNode` | 编辑只做零值回填、不做类型校验：把发起节点（类型 1）改成审批节点（类型 2）而没配审批人，或把审批方式改成混合却没补另一侧，全部放行 | 回填之后统一走 `checkApprovalNode`，改类型/改方式产生的半截配置在保存前拦住；真正改挂载链时还要求目标审批链存在 |
| `AddBizApprovalFlowNode` | 不校验 `flow_id` 是否存在，随便传一个 id 都能落库，产生永远解析不到、也不会被整链保存覆盖掉的孤儿节点 | 新增前先 `GetSingle` 查审批链，不存在直接拒绝 |

新增 `pkg/unitTest/morekit_ApprovalNodeRule_test.go` 4 例：组织型节点只配人员被拒且文案点明缺组织、发起节点改成混合审批且无人员被拒、孤儿 `flow_id` 被拒、整链保存混合节点缺一侧被拒且事务回滚后流程不残留。既有 `TestEditBizApprovalFlowNodeKeepsKeys` 改为先造审批链再挂节点。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.40 变更

库句柄与审计日志兜底 4 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitrepository` | `BaseRepository` 八个方法直接读 `b.db`，宿主漏调 `SetDBManager` 或传了 nil 时，`GetSingle`/`GetPage`/`Add`/`BatchRemove` 会对空接口调方法，宿主界面当场 panic | 新增 `ErrDBUnavailable` 与 `ensureDB()`，八个方法入口早退并落一条 `Logger`；`baseEntity` 补齐 `Id`/`CTime`/`UTime`/`IsDeleted` 四字段完整性校验，且排在校验库句柄之前，实体写错字段名仍报 `ErrEntityBase` |
| `pkg/morekit` 的 `SetManagerLogger` | 传 `nil` 会把包级 `Logger` 置成 nil 函数，之后 `CheckLatestVersion`/`GetSysInfo`/`Log` 的失败路径一调就空指针 panic | 与 v0.4.35 的 `RepositorySetLogger` 同规则：`nil` 回落到 `log.Printf` |
| 同上，`Log` | 只有消息正文按 32 字截断，宿主自传的 `title` 原样落库；PG 侧 `sys_log.logtitle` 是 `varchar(32)`，超长会让整条审计日志写入失败 | 抽出 `logTitleMax = 32`，显式标题与消息共用同一截断 |
| `pkg/morekit` 的 `CheckLatestVersion` | 不校验 `currentVersion`，空串进 `CompareVersion("", latest)` 恒为 -1，宿主没设版本时永久误报"有更新" | 空版本直接返回错误并记日志，不再比对 |

新增 `pkg/unitTest/morekit_DBGuard_test.go` 3 例：`SysUserRepo(nil)` 的 `GetSingle`/`GetPage`/`Add`/`BatchRemove` 返回 `ErrDBUnavailable` 不 panic、库未注入且日志函数置 nil 时 `Log` 正常返回、显式 50 字标题落库后 `logtitle` 为 32 字。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.39 变更

结构化改码 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kittextedit` | `Apply` 的 append 幂等判断用 `strings.Contains(text, new)`：要追加的块只要在文件中间出现过（比如单行 `return nil`、单行 `}`）就静默认为"已追加"，实际什么都没写 | 改为只在**末尾**命中（`TrimRight` 后 `HasSuffix`）才算已应用 |
| 同上 | `ParseProject` 不查重目标文件：`files` 里 `a.go` 与 `./A.GO` 会被当成两个条目各自按原内容试运行，写盘时后一份覆盖前一份，前一份编辑静默丢失 | 按 `strings.ToLower(filepath.Clean(path))` 归一后查重，重复直接报错 |
| 同上 | `ApplyProject` 写到第 N 个文件失败时返回 `nil, err`，前面已落盘的文件清单被丢掉，调用方无法据此回滚或核对 | 失败时一并返回已落盘的文件列表 |

新增 `internal/kittextedit` 2 例：`a.go` 与 `./A.GO` 重复目标被拒绝、追加块在文件中间出现时仍追加到末尾（`changed=1` 且内容以空行分段）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.38 变更

上传/文件读取/导出 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitfile` | `uploadSmallFile` 把整个上传件读进 `bytes.Buffer` 再落盘：`UploadMode=1` 强制小文件或宿主把阈值调大时，一个 GB 级文件会把内存吃满 | 改成 `io.Copy` 流式直写目标文件，失败时删掉半截文件；内存占用与文件大小解耦 |
| 同上 | `ReadProjectTextFile` 拿 `info.Size() > maxBytes` 判超限，`maxBytes<=0`（调用方不限制）时任何有内容的文件都被判“类型或大小不受支持” | `maxBytes>0` 才判超限，`<=0` 视为不限制 |
| `internal/kitexport` | `ExportAndSave` 用 `os.WriteFile` 直接写目标路径，写到一半失败会留下半截文件（其余写盘路径早已原子化） | 改走 `kitfile.WriteAtomic`，临时文件加改名 |

新增 `pkg/unitTest` 3 例：`UploadMode=1` 下 32KB 上传件落盘内容逐字节一致、`maxBytes=0` 可读 `maxBytes=4` 被拒、另存为后目录里只剩目标文件且内容含数据。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.37 变更

头像落盘与窗口胶水 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `pkg/morekit` `morekit_service_sys.go` | `UpAvatar` 直接拿 `userId + ext` 当文件名落盘，宿主传 `../x`、`a/b` 就能把文件写到缓存目录之外；而且先写文件再查用户，用户不存在时会留下孤儿头像 | userId 先过白名单（字母/数字/下划线/短横线），并且先确认用户存在再 `MkdirAll` + 写盘 |
| `pkg/kitwails` | `Logger` 是可直接赋值的公共变量，宿主置 `nil` 关日志后，任何一条 `SaveFileBox` / `SelectDirectory` / 窗口尺寸错误路径都会空指针 panic | 新增内部 `logf()`，`Logger == nil` 时静默丢弃，调用点全部改走它 |
| 同上 | `SetWindowSize` 只夹取用户尺寸，没判 `WorkArea` 是否有效；多屏热插拔或远程会话下工作区为 0×0 时窗口会被缩成不可见 | 工作区宽或高 `<=0` 时记日志并返回 `false` |

新增 `pkg/unitTest/morekit_Avatar_test.go` 3 例：4 组非法 userId 被拒且缓存目录外无残留文件、用户不存在时不落盘、正常用户写头像后文件与 `user.Avatar` 一致。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.36 变更

快照/工具/设备 5 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitsnapshot` | 快照表 SQL 用 `?` 占位，宿主把 PostgreSQL 句柄传进来时语法直接报错（其余仓储层全是 `$N`） | `SELECT` / `UPSERT` 统一改 `$1..$3`，SQLite 驱动同样支持，两库通用 |
| `internal/kitutility` | `SqlQuote(nil)` 走 `ToString` 得到空串，产出 `''` 而不是 `NULL`——种子脚本里本来要写 NULL 的列被写成空串 | nil 直接返回 `NULL` |
| 同上 | `AppDataPath` 只校验应用名非空，`../evil`、`a/b`、`.` 这类入参会被 `filepath.Join` 拼出配置根之外的路径 | 应用名含分隔符或等于 `.` / `..` 时直接报错 |
| `internal/kitdevice` | `GetDiskTotalGB` 固定查 `/`，Windows 下 gopsutil 把它解析成**当前所在盘**，程序装在 D 盘就报 D 盘容量 | 新增 `diskRoot()`，Windows 取 `%SystemDrive%`，其他平台仍是 `/` |
| 同上 | `GetDefaultIP` 用外网 UDP 探路由，完全离线（内网机房、断网）时返回空串，前端拿不到本机地址 | 探测失败时回退首个非环回 IPv4 |

新增 `pkg/unitTest/morekit_AppData_test.go` 3 例：5 组非法应用名被拒且正常名以应用名结尾、`SqlQuote(nil)` 得 `NULL` 与引号转义、快照表在 `$N` 占位符下建表 + UPSERT + 缺失键返回 `nil,nil`。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.35 变更

门面层 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `pkg/morekit` `morekit_schema.go` | `DBResetTables` 在事务里就往 `done` 追加表名，后面某张表的种子语句写坏导致整批回滚时，仍把前面几张表报成“已完成”——宿主据返回值记账就会认为数据已重置 | 事务内改用局部清单，事务成功后才作为返回值；失败一律返回空清单 |
| `pkg/morekit` `morekit_repository.go` | `RepositorySetLogger(nil)` 会把 `kitrepository.Logger` 覆盖成 nil 函数，之后任何一条失败 SQL 走到 `Logger(...)` 直接空指针 panic | 传 nil 视为“没配”，保留默认 `log.Printf` |
| `pkg/morekit` `morekit_version.go` | `DBUpVersion` 不校验版本串，传空会把 `sys_dict` 里的 `CurrtVersion` 覆盖成空串，宿主下次 `CheckLatestVersion` 就失去当前版本基线 | 空版本直接报错，不落库 |

新增 `pkg/unitTest/morekit_ResetTables_test.go` 3 例：两表批次第二张表种子写坏时返回清单为空且两张表数据完整回滚、`RepositorySetLogger(nil)` 后查不存在的表仍能正常返回错误（不 panic）、`DBUpVersion` 拒绝空版本且正常版本可写入。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.34 变更

分页/批删/编码/gRPC 4 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitrepository` | `GetPage` 只把 `size<=0` 兜成 8，没有上限：前端把 `Page_Size` 传成 9999 就一次拉全表，与 `GlobalService.GetList` 的 `maxPageSize=500` 口径不一致 | 新增 `maxPageSize = 500`，超限按 500 截断，`Total` 仍是 `COUNT(*) OVER()` 的真实总数 |
| 同上 | `BatchRemove` 把整份 id 列表拼进一条 `IN (...)`，SQLite 默认只允许 999 个绑定变量，删 1200 条直接整条报错（一条也没删） | 新增 `batchRemoveChunk = 400` 分片执行并累计影响行数；空 id 校验提到所有分片之前，避免前几片已删、后面才报错留半截 |
| `internal/kitencoding` | `DecodeText` 只认 UTF-8 BOM，记事本“Unicode”（UTF-16LE BOM）与 Excel 导出的 CSV（UTF-16）会整段按 GBK 解成乱码且不报错 | 先按 `FF FE` / `FE FF` 分支走 UTF-16 解码，奇数主体字节显式报错，其余维持 UTF-8 → GBK 的原有判定 |
| `internal/kitgrpc` | `CallOptions(maxMsgSize)` 原样透传，宿主传 0（常见“没配置”）时 `MaxCallRecvMsgSize(0)` 会让每条消息都判超限 | `<=0` 回落 `defaultMsgSize = 4MB`，与 grpc 默认值一致 |

新增 `pkg/unitTest/repository_page_batch_test.go` 3 例（520 行表 + `Page_Size=9999` 只能取回 500 条且 `Total=520`、1200 条一次 `BatchRemove` 全部生效、含空 id 的列表整体拒绝不乱删）、`morekit_Encoding_test.go` 追加 2 例（两种 UTF-16 BOM 解出原文、奇数主体字节报错）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.33 变更

上传与文件名 3 处：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitfile` | `SafeFileName` 只处理非法字符与纯点名，没管 Windows 设备名：导出名取到 `CON`、`con.txt`、`COM1` 时，`os.Create` 实际去打开设备而不是文件，导出静默失败或写进空设备 | 新增设备名表（CON/PRN/AUX/NUL/COM1-9/LPT1-9），带扩展名同样命中，一律回退 `export` |
| 同上 | `generateUploadFileName` 只用 `UnixNano` 的 base36 做存储名，同纳秒并发上传会算出同一个名字，两次上传互相覆盖（丢文件且无报错） | 追加 4 位随机十六进制码 |
| 同上 | `UploadResult.SavePath` 用原始 `subDir` 拼，`./docs`、`a/../docs` 这类入参会让回填路径与磁盘真实位置不一致，前端拿它拼下载地址就 404 | 用校验过的相对路径 `rel` 拼 |

新增 `pkg/unitTest/morekit_FileSafety_test.go` 2 例：10 组文件名（设备名带/不带扩展名、纯点名、非法字符、正常中文名）清理结果、越界子目录被拒且合法上传的 `SavePath` 与磁盘位置一致。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.32 变更

kitdb 2 处，第 1 处会让**整数列落成 REAL**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitdb/kitdb.go` | `ColumnTypeOfValue` 把 int/int8…uint64 与 float32/64 一起归到 `REAL`，动态建表时整型列被声明成浮点：超过 2^53 的 id、计数在 SQLite 的 REAL 亲和性下丢精度，PG 侧真要按 REAL 存取更早失真 | 整数系列单独返回 `INTEGER`，浮点保留 `REAL`，布尔仍 `INTEGER` |
| `internal/kitdb/sqlite.go` | 库名直接拼进文件路径且无任何校验：`DBName` 为空时生成 `.db` 隐藏文件，传入 `../x` 或带分隔符的值可把库写到配置目录之外 | 新增 `dbNamePattern`（仅字母数字下划线短横线）与空值校验，在建目录、开库之前拒绝 |

新增 `pkg/unitTest/kitdb_type_test.go` 2 例：8 种值到列类型的映射（含 `1<<60` 仍为 INTEGER）、5 种非法库名被拒且合法库名可正常开库。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.31 变更

IAM 门面与启动装配 4 处，第 1 处是一段**永远为 nil 的错误判断**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys.go` | `currentRoleIDs` 写 `roles, _, _, err := getUserRelevantInfo(...)`，但该函数只有 4 个返回值 → `err` 实际被声明成 `[]string`，`if err != nil` 永远为假，查库失败既不记日志也不影响结果，RBAC 侧等于静默失明 | `getUserRelevantInfo` 增加 `err` 返回（第 5 个值），三处调用点显式处理：登录与快照同步失败即返回错误，角色解析失败记日志 |
| 同上 | `getOrgListByUserId` 用 `if err != nil || len(list) == 0 { return nil }`，查库失败与"该用户没组织"表现一致，`GetUserOrgList` 一律回"暂无数据" | 失败分支单独记 `Logger`，空结果照旧返回 nil |
| `morekit_bootstrap.go` | `Bootstrap` 不校验 `DBName`、`CacheDirName`，空库名会落到 `.db` 之类的隐式文件名；空版本号还会把库里已经写好的 `CurrtVersion` 覆盖成空串 | 前两项必填校验前置；版本为空跳过同步并记日志 |
| `morekit_schema.go` | `DBResetTables` 逐表"删表数据 + 补 DDL + 灌种子"，全程无事务：第 3 张表种子写坏时，前 2 张已经被清空，宿主看到的是半重置库 | 先整体校验表名，再在单事务内执行，任一步失败整体回滚（SQLite/PostgreSQL 都支持事务内 DDL） |
| `morekit_manager.go` | `CheckLatestVersion` 对 `sys_dict` 里空版本值不做判断，`CompareVersion(cur,"")` 返回"当前更新"，前端显示"已是最新" | 空值记日志并显式报错 |

新增 `pkg/unitTest/morekit_ResetTables_test.go` 3 例：坏种子触发整体回滚（原数据仍在、`done` 为空）、非法表名在写操作前被拒、`Bootstrap` 缺库名/缺缓存目录名分别报错。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.30 变更

基础工具 2 处，第 1 处会在精简环境里**把配置文件写进当前工作目录**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitutility` | `AppDataPath` 直接 `filepath.Join(os.Getenv("AppData"), appName)`：服务账户、精简容器或 CI 里该变量为空时，Join 出来是裸应用名（相对路径），配置/缓存全落到进程工作目录，换个启动目录就"丢配置" | 取到的 base 不是绝对路径时回退 `os.UserConfigDir()`，仍失败则显式报错；应用名空串也直接报错 |
| 同上 | `CompareVersion` 逐段 `strconv.Atoi` 且忽略 err：`v0.4.29` 的首段 `v0` 转数字失败记 0，`0.4.29-beta` 的末段同样记 0，于是"带前缀/后缀的版本号"永远比成旧版本或相等，`CheckLatestVersion` 会漏报更新 | 新增 `versionParts`：先剥 `v`/`V` 前缀，每段只取前导数字（`29-beta` → 29），空段记 0 |

新增 `pkg/unitTest/morekit_VersionPath_test.go` 2 例：带 `v` 前缀与 `-beta` 后缀的版本序列比较、配置目录解析为绝对路径且已创建（空应用名报错）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.29 变更

导出、端口与模板三个小包 5 处，第 1 处会让**每份导出的 Excel 多出一张空表**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `internal/kitexcel` | `NewFile` 在 `excelize.NewFile()` 的默认 `Sheet1` 之外再建目标表，从不删默认表 → 指定 `"明细"` 导出的文件里永远多一张空白 `Sheet1`，打开先落在空白页 | 目标表建好后 `DeleteSheet("Sheet1")` 并 `SetActiveSheet`；表名本就是 `Sheet1` 时直接写入 |
| 同上 | `SetColWidth` 文档写"列号从 1 开始"，实现却是 `ColumnNumberToName(col + 1)`，传 1 设到 B 列；`Build` 又传 0 基索引，两处口径相反 | 统一为 1 基：实现直接用 `col`，`Build` 传 `i+1`；非正列宽直接忽略 |
| 同上 | `Build` 用完 `*excelize.File` 从不 `Close`，每次导出都留一份未释放的工作簿（临时文件与内存） | `defer f.Close()` |
| `internal/kitnetwork` | `IsPortActivate` 对 `0` / 负数 / 超过 65535 的端口同样走 `net.Listen`，必然报错后返回"已占用"，语义含混 | 先判范围，非法端口直接按不可用返回 |
| 同上 | `GetFreePort` 每段都从段首线性扫，多个进程同时取端口会撞同一个号（先探测后使用的窗口内被抢） | 每段随机起点后环绕扫描，减小并发碰撞 |
| `internal/kittemplate` | `LoadTpl` 注释写"解析并缓存模板文件"，实现每次都重新读盘、渲染并覆盖写目标文件，注释与行为不符 | 注释改为实际语义，错误文案统一中文并带上文件路径 |

新增 `pkg/unitTest/morekit_ExportNetwork_test.go` 2 例：导出文件只有一张指定表且 A/B 列宽分别为 20/10（旧的 1 基调用会落到 B/C）、非法端口按不可用处理且 `GetFreePort` 落在 2000-60000 段内。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.28 变更

门面层 4 处静默问题，第 1 处会在无参调用时**把整张用户表捞回来**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_sys_helper.go` | `GetSysUserDtoMapByIds` 直接把 `ids` 塞给 `SysUserDto.IdIn`，而 `Where.InAny` 对空切片是跳过条件 → 传空 id 列表（如日志里一个操作人都没有时）会 `SELECT` 全表用户再转成 map，既是白干一次全表扫，也把无关用户数据带进内存 | 先过滤空串并去重，空集直接返回空 map |
| `morekit_global_service.go` | `GetSysInfo` 查本地 `sys_dict` 写 `if dict, err := ...; err == nil`，查库真失败时被当成"没配产品名"静默降级，界面上产品名直接空白且无任何痕迹 | 区分 `ErrRecordNotFound`（正常缺配置）与其他错误（记 `Logger` 日志） |
| 同上 | `Log` 调 `AddSysLog` 丢弃返回结果：审计日志落库失败（表缺失、磁盘满、库锁）时调用方以为写成功，事后查日志才发现"什么都没记" | 检查 `res.Code`，失败走 `Logger` 留痕，调用方行为不变 |
| `morekit_llm.go` | `LLMNewResolver` 形参写成 `_ context.Context` 却内部硬编码 `context.Background()`，调用方传的 ctx、超时与取消信息全部丢弃 | 直接透传调用方 ctx |

新增 `pkg/unitTest/morekit_GlobalService_test.go` 2 例：空/纯空串/重复 id 的用户映射（空列表必须返回空 map，重复 id 只回一条）、日志表缺失时 `Log` 不 panic 且走日志通道报错。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.27 变更

审批域四个 `Edit` 方法，半截载荷会把业务键清空（节点从审批链上摘掉、待办与记录断链、审批信息与业务脱钩），末处是节点排序号吞错：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_biz_approval_flow_node.go` | `EditBizApprovalFlowNode` 回填了节点类型/排序号/审批方式/组织/人员/操作人，**唯独没回填 `FlowId`、`NodeId`**：前端只提交"改节点名"时 `flowid` 被写成空串，节点当场从审批链上消失，`ResolveApprovers` 按 `flowid` 取节点也再找不到它 | 零值回填补上 `FlowId`、`NodeId` |
| 同上 | 唯一性重查只在"键变了"时才跑，而键被清空恰好算"变了"，于是拿空 `flowid` 去查，重复与否全看库里有没有别的空链节点 | 回填后改为无条件重查并**排除自身**（`e.Id != dto.Id`），重名重号一律拒 |
| `morekit_service_biz_approval_task.go` | `EditBizApprovalTask` 没回填 `ApprovalId`、`NodeId`、`Approvaler`：只改任务状态就把待办写成三键全空的孤儿行，审批完成按审批号推进节点会漏掉它 | 三键零值回填；查重改无条件 + 排除自身 |
| `morekit_service_biz_approval_record.go` | `EditBizApprovalRecord` 没回填 `BizId`、`NodeId`、`Approvaler`：只补审批意见，记录就与业务、节点、审批人全部脱钩，审批留痕查不出来 | 三键零值回填；查重改无条件 + 排除自身 |
| `morekit_service_biz_approval.go` | `EditBizApproval` 没回填 `BizId`、`FlowId`：只改当前节点就把 `bizid`/`flowid` 清空，业务单再也关联不到审批，且 `dto.BizId != old.BizId` 恒真、查重条件带空值 | 两键零值回填；查重改无条件 + 排除自身 |
| `morekit_service_biz_approval_flow_node.go` | `AddBizApprovalFlowNode` 算排序号写 `if list, err := ...; err == nil`，查库失败静默按 1 → 新节点插到链首，后续按排序号取"第一个审批节点"会取错人 | 显式判错并回传原因 |

新增 `pkg/unitTest/morekit_Service_ApprovalEdit_test.go` 4 例：节点只改名时 `flowid`/`nodeid` 保留、待办只改状态时审批号/节点号/审批人保留、记录只补意见时三元组保留、审批只改当前节点时 `bizid`/`flowid` 保留。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.26 变更

角色、操作、字典域 6 处缺陷，第 1 处会**让管理员角色失去删除保护**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_role.go` | `RemoveSysRole` / `BatchRemoveSysRole` 只按 `IgnoreRootsRole(id)` 的硬编码 UUID 白名单保护保留角色；换机器或重建库后 UUID 重生成，`admin`/`super_admin`/`root` 角色可被直接删除，删完所有管理员集体失去权限 | 新增 `rootRoleCode(roleCode, id)`：以表内 `rolecode` 为准（复用 `rootRoleCodes`），UUID 白名单只作旧库兜底；单删先查实体、批删先按 `idIn` 捞 |
| 同上 | `BatchRemoveSysRole` 用 `filtered := ids[:0]` 就地改写调用方切片 | 新建切片 |
| 同上 | 删角色只删 `sys_role`，`sys_role_permis`（该角色全部授权）与 `sys_user_org_role`（用户-角色绑定）全留着：用户带着已删角色的 id，`getMenuIdsByRoleIds` 还会按它算菜单 | 删完调 `clearRoleAssets`，两类各按 `In` 一次 `BatchRemove` |
| 同上 | `AddSysRole` 算排序号写 `if list, err := ...; err == nil`，查库失败静默按 0 → 新角色插到列表最前 | 显式判错并回传原因 |
| `morekit_service_sys_action.go` | 删操作只删 `sys_action`，`sys_role_permis` 里 `actionid` 指向它的授权位变成悬空行，矩阵里勾了也点不动 | 单删与批删后调 `clearRolePermisByActions`，按 `actionid IN (...)` 一次 `BatchRemove` |
| `morekit_service_sys_dict.go` | `AddSysDict` 同类吞错：算排序号时 `err == nil` 才处理，失败就按 1 插到最前 | 显式判错 |

新增 `pkg/unitTest/morekit_Service_RoleAction_test.go` 5 例：`admin` 角色按 rolecode 拦删而普通角色可删、批删不改写入参且保留角色不动、删角色清授权与绑定、删操作清授权位且不误删其他位、新角色排序号顺延。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.25 变更

账号域 4 处缺陷，第 2 处会**就地改写调用方的切片**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_user.go` | `EditSysUser` 查出原记录只为取旧口令，随后用请求 DTO 整行覆盖：只改账号名时 `phone`/`avatar`/`wkno`/`remark`/`accounttype` 全被清成零值（账号类型 0 = 非超管，顺手降权） | 取回原实体后按字段合并（字符串非空、`accountType` 非零才覆盖）；`isActive` 保留 0/1 业务语义，仍以请求值为准，注释写明 |
| 同上 | `BatchRemoveSysUser` 用 `filtered := ids[:0]` 复用入参切片，剔除保留账号时就地覆盖调用方数组；调用方若拿这同一份 ids 记日志或做后续操作，看到的是被改过的内容 | 新建切片，不改入参 |
| 同上 | `RemoveSysUser` / `BatchRemoveSysUser` 只删 `sys_user`，`sys_user_org_role` 里的绑定全留着：用户已删但仍挂在组织/角色上，按组织展开审批人或角色成员时还能把人算进来 | 删完调 `clearUserBindsByUsers`，按 `userid IN (...)` 一次 `BatchRemove` |
| 同上 | `AddSysUser` 不校验账号唯一，重复账号能建出多条，登录 `GetSingle` 取到哪条看数据库返回顺序 | 落库前按 `accountno` 查一次，命中即报"账号已存在" |

新增 `pkg/unitTest/morekit_Service_User_test.go` 4 例：只改账号名时其余字段保留、批量删除不改写入参且不动保留账号、删用户清绑定且不误删他人、重复账号被拒。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.24 变更

组织邻接树与启动装配 5 处缺陷：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_org.go` | `EditSysOrg` 上溯父链写 `if next, err := ...; err == nil { current = next } else { break }`，查库出错被当成"链到头"静默放行，脏数据下的环检测也跟着失效 | 与 `EditSysCategory` 对齐：`ErrRecordNotFound` 视为链结束，其他错误直接回传原因 |
| 同上 | 删除组织只删 `sys_org` 一行，`sys_user_org_role` 里 `orgid` 指向它的绑定全留着：用户"属于"一个已不存在的组织，按组织展开审批人时还能把人算进来 | 单删与批删删完后调 `clearUserBindsByOrgs`，按 `orgid IN (...)` 一次 `BatchRemove` |
| 同上 | `BatchRemoveSysOrg` 对每个 id 单独查子节点 | 改用已有的 `SysOrgDto.ParentIdIn`，一次 `parentid IN (...)` |
| `morekit_bootstrap.go` | 打开 sqlite 后任一步失败（快照表、种子数据）直接 return，连接不关：宿主重试启动会累积句柄并占住库文件（Windows 上表现为删不掉、重命名失败） | 加 `ok` 标志 + `defer`：非成功返回先把 db `Close()` |
| 同上 | `BootstrapConfig` 文档写"空字段走包内默认值"，但 `EnableShare` 零值 false 直接把共享功能关掉，与包内 `EnableShare = true` 默认相反 | 字段注释改为"零值即关闭，需要共享时必须显式置 true"，不再暗示会自动取默认 |

新增 `pkg/unitTest/morekit_Service_Org_test.go` 4 例：父级不存在报错、父级选子孙报环、删组织清绑定且不误删其他组织、批量删除命中子节点时整批拒绝且不删任何行。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.23 变更

用户-组织-角色绑定 4 处缺陷，第 1 处会**静默删掉用户已有绑定**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_user_org_role.go` | `BindUserOrgRoles` 里 `if seen[key] \|\| existingSet[key] { continue }` 把"已存在的期望组合"直接跳过，没登记进 `seen`；后面的 `toRemove` 判断 `!seen[...]` 就把这些行当陈旧行软删。结果：**重绑时凡是原本就绑着（且仍在勾选里）的组织/角色，全被删掉**，用户保存后权限反而变少 | 先 `seen[key]=true` 登记期望，再判断 `existingSet` 决定是否插 |
| 同上 | 两份按驱动分支的事务代码（`*pgxpool.Pool` 与 `*sql.DB`），删除走逐条 `UPDATE` 循环，插入两套占位符（`$N` 与 `?`） | 统一走 `kitdb.Transact`，删除复用 `SysUserOrgRoleRepo(tx).BatchRemove`，插入一套 `$N` 占位符两库通用；删掉 `database/sql`、`pgxpool` 两处直接依赖，函数体净减约 60 行 |
| 同上 | `EditSysUserOrgRole` 与 `EditSysLog` / `EditSysRolePermis` 同类：查原记录只为判存在，随后整行覆盖，半截 payload 把 `userId`/`orgId`/`roleId` 清成空串（绑定变成无效行） | 取回原实体后按非空字段合并 |
| 同上 | `ClearByUser` 逐条 `Remove`，N 次往返且失败留半清 | 收 id 一次 `BatchRemove`，空列表直接返回成功 |

`BatchAddSysUserOrgRole` 也一并加固：批内按 `user|org|role` 去重、按 `userid IN (...)` 一次取回已有绑定跳过、整批放进一个事务（原来逐条 `Add`，中途失败留半套且会插重）。新增 `pkg/unitTest/morekit_Service_UserOrgRole_test.go` 4 例：只改 `orgId` 时其余字段保留、重绑保留仍在勾选里的既有行且不入重、批量新增批内与跨批都不重复、清空只影响本人。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.22 变更

分类邻接树与登录快照的 5 处缺陷，第 1 处会**挂住整个请求**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_category.go` | `EditSysCategory` 顺父链上溯时 `if err != nil \|\| parent == nil { break }`，查库出错被当成"链到头"静默放行；表里历史脏数据已有环时 `for current != ""` 永不退出，请求线程和连接一起挂死 | 区分 `ErrRecordNotFound`（父级不存在，直接报错）与其他错误（回传原因）；上溯加 `maxCategoryDepth=64` 步数上限，超限报"层级异常，可能存在循环引用" |
| 同上 | 删除菜单节点不留痕，`sys_role_permis` 里指向它的授权变成孤儿行：角色重新登录后权限列表里出现点不开的菜单，`GetSysRolePermisByRole` 也照样返回 | 单删与批删删完后各调一次 `clearRolePermisByMenus`，按 `menuid IN (...)` 一次 `BatchRemove` |
| 同上 | `BatchRemoveSysCategory` 对每个 id 单独查一次子节点，删 20 条就是 20 次往返 | `SysCategoryDto` 新增 `ParentIdIn`，改成一次 `parentid IN (...)`，命中即报首个冲突父级 |
| `morekit_global_service.go` | `SyncCurrentUserInfo` 查库失败（含用户不存在）时用请求 DTO 造一个空用户照样 `SetCurrentUserInfo` 并返回成功：审计操作人全变空、`IsActive`/`AccountType` 归零，登录态看起来"正常"但其实没有身份 | `ErrRecordNotFound` 报"未查询到该用户"，其他错误回传原因，都不再写快照 |
| 同上 | `GlobalService.GetList` 对 `pageSize` 只兜下限不限上限，传 100000 就一次拉全表 | 加 `maxPageSize=500` 上限 |

`SysRolePermisDto` 同步新增 `MenuIdIn`（`db:"-"`，只作查询条件，不影响 wails 绑定）。新增 `pkg/unitTest/morekit_Service_Category_test.go` 4 例：父级不存在必须报错、脏环 20ms 内返回而非挂死、删菜单清授权且不误删他行、不存在的用户不许同步成功。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.21 变更

权限矩阵与窗口控制的 4 处缺陷，第 1 处会**把授权写成孤儿行**：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_role_permis.go` | `EditSysRolePermis` 查出原记录只为判存在（结果丢给 `_`），随后拿请求 DTO 整行覆盖。权限矩阵前端通常只回传被改动的那一格，`roleid`/`menuid` 会被清成空串，授权行与本角色脱钩且再也查不出来 | 取回原记录后逐字段合并（`actionId` 允许保持空，模块占位行本来就是空） |
| 同上 | `ClearByRole` 逐条 `Remove`，N 次往返且中途失败留下"清了一半"，前端重试还可能撞到已删行 | 先收 id 再一次 `BatchRemove`（单条 `UPDATE ... IN`），空列表直接返回成功 |
| 同上 | `grantRoleMenus` 建角色时逐条 `Add` 补几十条菜单授权，中途失败留半套，且没有批内判重 | 先整批判重生成待插列表，再在一个事务里批量插入；同批重复 `menuId` 不会插重 |
| `pkg/kitwails` | `SetWindowSize` 不校验尺寸，前端传 0 或负数时窗口被缩成不可见（`SetBounds` 照样执行） | `width<=0 || height<=0` 直接返回 false 并记日志 |

新增 `pkg/unitTest/morekit_Service_RolePermis_test.go` 3 例：只提交 `dataScope` 时 `roleid`/`menuid`/`actionId`/`extensions` 必须原样保留；`ClearByRole` 清空本角色且不碰其他角色；`EnsureRoleMenuGrants` 首轮补 2 条、第二轮 0 条（幂等）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.20 变更

`internal/kitfile` 与 `internal/kitencryption` 的 6 处缺陷，第 1 处是**用户改密会失败**级别：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitencryption.go` | `BcryptHash` 把口令原文直接交给 bcrypt，而 bcrypt 只吃 72 字节、新版 `x/crypto` 对超长入参**直接返回错误**。24 个汉字（72 字节 ≈ 24 汉字）以上的口令在注册/改密时被拦，且错误是英文原文透传给用户 | 新增 `bcryptInput`：≤72 字节原样，超长先取 SHA256 十六进制（64 字节）；哈希与校验同一规则，历史短口令哈希完全不受影响 |
| `kitencryption.go` | `Argon2idVerify` 直接采信哈希串里的 `m=` 参数，被改成 `m=4194304` 就会真去申请 4GB 内存 | 加 `argon2MaxMemory/Time/Parallel` 上限（m≤1M、t≤32、p≤32），越界直接报错 |
| `kitencryption.go` | `RsaDecrypt` 只认 PKCS1，`openssl genpkey` 产出的 PKCS8 私钥解不了 | PKCS1 失败后回退 `ParsePKCS8PrivateKey`，非 RSA 明确报错 |
| `kitencryption.go` | `Base64URLEncode` 注释写"不含 +/="，实际用的 `URLEncoding` 保留 `=` 补位 | 改注释为实际行为，并指明需要无补位时用 `RawURLEncoding` |
| `kitfile.go` | `SafeFileName("..")` 原样返回 `..`，拼进导出路径会跑到父目录；结尾的点与空格在 Windows 上还会被吞掉 | 纯点/纯空白名一律回退 `export`，并 `TrimRight(". ")` |
| `kitfile.go` | 三个覆盖写（`WriteFile` 非追加、`WriteJSON`、`WriteGob`）直接 `os.WriteFile`/`os.Create`，写到一半失败就把原文件截成半截；`uploadLargeFile` 的 `.part` 用 `os.Create` 落到 0644，与小文件的 `0o600` 不一致；`IsFolderExist` 建目录还用 `os.ModePerm` | 覆盖写统一走 `WriteAtomic`（内存编码 + 同目录临时文件 + 改名），`.part` 改 `0o600`，建目录改 `dirPerm` |

新增 4 个用例：240 字节口令可哈希可校验、且其 80 字节前缀必须判否（证明没被截断）、72 字节边界仍走原算法；`m=4194304` 的 argon2 哈希串必须报错而正常哈希不受影响；PKCS8 私钥解密成功；`SafeFileName` 对 `..` / `...` / ` .. ` 回退 `export`、`a.` 修剪成 `a`。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.19 变更

审批域与全库 `EnrichInfo` 的 3 处缺陷，第 1 处是**审批权限被放大**的语义问题：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_biz_approval_flow.go` | `ResolveApprovers` 完全不看节点的 `approver_type`（1=组织 2=人员 3=混合）：人员型节点只要 `org_ids` 还留着旧值，整组织的人都会被算成审批人；组织型节点同理会把残留的个人 id 并入。等于**节点配的是两个人，实际审批人是一整个部门** | 按 `approver_type` 分流：`1` 只展开组织、`2` 只取显式人员、`3` 两侧合并；`0`（历史数据未设）保持原来的两侧都取 |
| 同上 | 组织展开写成 `if rels, err := ...; err == nil`，**查询失败被静默吞掉**，最后误报"该审批链的审批节点未配置有效的审批人"——把表缺失/库故障伪装成配置错误 | 查询失败直接返回"展开组织审批人失败：<原因>" |
| `sys_log.go` + 5 个 `biz_approval*.go` | 六处 `EnrichInfo` 收集操作人 id 都不去重，整页列表同几个人时占位符个数与行数同阶，大批量列表会顶穿 SQLite 单语句参数上限（v0.4.18 只修了 `sys_log` 一处，其余五处漏了） | 抽出 `dedupNonEmpty`（过滤空串 + 保序去重），六处统一调用，同一份实现 |

新增 `pkg/unitTest/morekit_KitRepository_Biz_test.go` 3 例：人员型节点带残留组织 id 时组织成员不得进审批人、混合型节点两侧都要取、`sys_user_org_role` 表被删后必须报"展开组织审批人失败"而不是"未配置有效审批人"。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.18 变更

账号域与审计日志的 3 处缺陷，第 1 处是**换机器后超管账号失去删除保护**的权限问题：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `morekit_service_sys_user.go` | `RemoveSysUser` / `BatchRemoveSysUser` 只认 `IgnoreRootUserIds` 里硬编码的两个 UUID。库重建或换机器后 UUID 必然重生成，超管账号（`accounttype=1`）不再命中白名单，**可以被直接删掉，删完没人能进系统** | 新增 `rootAccountType` 常量与 `isRootUser(accountType, id)`：以表内 `accounttype` 为准，UUID 白名单降级为旧库兼容兜底；单删先查出实体再判定，批量删先按 `IdIn` 捞出账号剔除保留项 |
| `morekit_service_sys_log.go` | `EditSysLog` 查出原记录只为判存在，随后拿请求 DTO 整行覆盖。补录表单只带部分字段时，未提交的标题、描述、操作人被一起清空 | 先取原记录，再按"请求里给了值才覆盖"合并；`remark` 同样按非空覆盖 |
| `sys_log.go` | `SysLogEnrichInfo` 收集操作人 id 不去重，整页日志都是同几个人时参数个数与行数同阶，大批量列表会顶穿 SQLite 单语句参数上限 | 操作人先去重再批量查，补齐逻辑与 `OperatorInfo` 回填不变 |

新增 `pkg/unitTest/morekit_Service_LogUser_test.go` 2 例（服务层首次进单测）：补录只带标题时原描述/操作人/级别/分类必须原样保留；动态生成的 `accounttype=1` 账号（不命中任何 UUID 白名单）单删与批量删都必须被拒绝，混合批量删只删普通账号。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.17 变更

仓储层查询路径的 3 处缺陷，其中第 1 处是**整表列表直接报错**级别的：

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitrepository.go` | 可空 `TEXT` 列（`remark` / `avatar` / `wkno` 等）只要有一行是 `NULL`，扫进 `string` 字段就报 `converting NULL to string is unsupported`，**整张表的列表查询全部失败**（外部 SQL 或历史数据写入 `NULL` 就会踩中） | 字符串字段的扫描目标改为 `nullStringSlot`，实现 `sql.Scanner`：`NULL` → 空串，`string` / `[]byte` 正常落值；槽位按行整块预分配，保持指针稳定 |
| `sys_user_org_role.go` | 三向补齐里任一维度查询失败就 `return`，前面已查好的用户信息一起丢掉；注释还写着"并发取列表"，实际是串行 | 单维度失败只记日志、跳过该维度，其余照常回填；注释按实际串行说明（SQLite 单连接下并发只会互相排队） |
| `category.go` | 关键字检索把宿主注入的列名直接拼进 `LOWER(%s)`，列定义里出现非法列名就是注入面 | 拼 SQL 前过 `identifierPattern` 白名单，非法列名跳过；全部被跳过时不写 `AND (...)` 空条件 |

性能代价（诚实记一笔）：字符串字段多了 `reflect` 写回与 `Scanner` 间接调用，单行扫描目标构造 **392ns → 467ns（+75ns/行）**，200 行列表多花约 15µs。换来的是任何可空列不再打断查询，这个交换值得。

新增 `internal/kitrepository/repository_robust_test.go` 3 例：非法关键字列不得变成恒真条件（未命中必须返回 0 行）、组织/角色表缺失时用户信息仍要补齐、`NULL` 列落为空串且列表查询成功。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿。

 ### v0.4.16 变更

`internal/kitdb` 与泛型仓储的缺陷扫查，4 处修完。**其中第一处是真实可触发的死锁**：SQLite 默认 `MaxOpenConns=1`，`Transact` 里的事务占着唯一连接，而事务适配器的 `GetTableColumns` 却转去问外层 `*sql.DB` —— 新连接要等事务结束、事务要等列信息，两边互等。宿主走 `ImportCategoryData` 导入分类数据（内部包了 `Transact` + `ensureCategoryTable`）时会整库卡死，且没有超时提示。

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitdb_tx.go` / `sqlite.go` / `pgsql.go` | 事务适配器的元数据查询走外层句柄，单连接池下与事务互锁 | 抽出 `sqlQueryer` / `pgQueryer` 接口与 `sqliteTableNames` / `sqliteTableColumns` / `pgTableNames` / `pgTableColumns` 四个函数，`*sql.DB` 与 `*sql.Tx`、`*pgxpool.Pool` 与 `pgx.Tx` 共用同一套实现；事务内一律走事务连接，`base` 字段随之删除 |
| `sqlite.go` | 启动体检用 `db.Ping()` 无超时，库被别人独占时宿主静默卡死 | 改 `PingContext`，10s 超时后返回明确错误 |
| `kitrepository.go` | `Add` 把 `baseEntity` 的错误吞掉继续走，实体缺 `Id`/`CTime`/`UTime`/`IsDeleted` 时 `reflect.Value.String()` 写入 `<invalid Value>`、`Int()` 直接 panic | `Add` 先取 `baseEntity` 并返回其错误；`expandFieldsForInsert` 逐个校验四个基础字段有效，否则返回 `ErrEntityBase` |

新增测试：`internal/kitdb/tx_meta_test.go` 2 例——单连接池下事务内查表名/列信息必须在 8s 内返回并提交成功（修复前必阻塞），以及回调返回错误时整体回滚且连接仍可用；`internal/kitrepository/entity_base_test.go` 1 例——缺 `Id` 的实体必须返回 `ErrEntityBase` 而不是 panic。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 七个包全绿（`internal/kitdb` 为本版新增测试包）。

 ### v0.4.15 变更

`internal/kittextedit`、`internal/kitschema`、`internal/kitdevice`、`internal/kitlang`、`pkg/kitwails` 的缺陷扫查，7 处修完，无签名变动，宿主无需改代码。

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kittextedit_apply.go` | append 到空文件（或纯空白文件）时先写 `"\n\n"`，结果文件以两个空行开头 | 空白内容直接落正文；非空文件仍是前后各一空行分段 |
| `kittextedit_project.go` | `ApplyProject` 的 `prepared.data` 只在写入前赋值、从未读取 | 删掉该字段 |
| `kittextedit.go` | 传来 JSON 数组等非法形态时，`single` 解析失败的 err 被忽略，报成"第 1 项参数不符合 replace 操作协议" | 解析失败直接报原始 JSON 错误 |
| `kitdevice.go` | `StartProcess` 启动后不 `Wait` 也不 `Release`，每次调用泄漏一个进程句柄 | `Start` 成功后 `Process.Release()`，与 `kitwails.OpenInExplorer` 一致 |
| `kitschema.go` | 只剥离 `/* */`，`--` 行注释原样进入 SQL；注释里一旦出现分号，`strings.Split(..., ";")` 会把 DDL 拦腰切断 | 新增 `lineCommentPattern` 剥掉 `--` 到行尾，DDL 干净后再切分 |
| `kitlang.go` | 通用定位函数的错误文案带 `validate_project:` 前缀，指向具体调用方，误导排查 | 去掉前缀 |
| `kitwails.go` | 无扩展名深链回落到 `index.html` 时只改 `URL.Path`，`RawPath` 残留会让带转义的路径仍按旧值取资源 | 同时清 `URL.RawPath` |

注：`--` 剥离后，最终执行的建表语句不再带注释，语义不变但 SQL 文本变短；`kitschema` 的 `SQL()` / `Tables()` 结果顺序与条数不变。

新增测试：`internal/kitschema/kitschema_test.go` 3 例（每条 DDL 必须解析出表名且无注释残留、作用域之和等于全量、表名去重且能取到单表 DDL），`kittextedit_project_test.go` 增加 1 例（空文件/单换行/非空文件三种追加形态与幂等）。`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 六个包全绿。

 ### v0.4.14 变更

`internal/kitllm` 与本机 Ollama 集成的一轮缺陷扫查，7 处修完，全部是"出错时误导或静默吞掉"的问题，正常路径行为不变，宿主无需改代码。

| 位置 | 问题 | 修法 |
| ---- | ---- | ---- |
| `kitllm_chat_openai.go` | 有的 OpenAI 兼容实现给完 `finish_reason` 就关流、不发 `data: [DONE]`，原逻辑一律返回 `io.ErrUnexpectedEOF`，正文已完整却被上层判成失败 | 记 `sawFinish`，已收到结束帧即按成功返回；两者都没有才报流中断 |
| `kitllm_chat_ollama.go` | `think` 被硬编码成 `false` 且无条件下发，`opts["think"]` 形同不存在，Qwen3 这类思考型模型在本机永远出不了思考 | 默认仍为 `false`（省算力，保持既有行为），`opts["think"]` 给 `true` 时放行 |
| `kitllm_chat_openai.go` | `num_predict` 只认 `int`、`temperature` 只认 `float64`，宿主从 YAML/JSON 传进来的 `float64` / `json.Number` 被静默丢弃，`max_tokens` 根本没发出去 | 新增 `intOption` / `floatOption`，兼容 `int` / `int64` / `float64` / `json.Number` |
| `kitllm_online.go` | `PullModel` 遇到 Ollama 的 `{"error":"..."}` 帧只当空状态跳过，下载失败被当成下载成功，前端会显示"已完成"而模型并不存在 | 解析 `error` 字段并立即返回原始失败原因；错误帧不再上报为进度 |
| `kitllm_install.go` | 启动后轮询固定 `time.Sleep` 十次，完全不看 `ctx`，取消后仍睡满 5 秒并继续打 HTTP | 改 `select` 监听 `ctx.Done()`，取消即返回 |
| `kitllm_install.go` | 模型验证超时（45s，多为显存不足或首次加载慢）也被报成"本机不支持此模型"，用户会误删能用的模型 | 区分 `DeadlineExceeded`，改报超时并提示换更小的模型 |
| `kitllm_install.go` | `findOllamaBinary` 靠 `dir == os.Getenv("ProgramFiles")` 在循环里分支选路径，且漏掉 `ProgramFiles(x86)` | 改成 `{环境变量, 子目录}` 列表，顺序查找 |

新增 `internal/kitllm/chat_stream_test.go` 5 例，用 `httptest` 假服务覆盖：缺 `[DONE]` 的完整流按成功、空流仍报错、`float64`/`json.Number` 参数不丢、Ollama `think` 默认关与显式开、下载错误帧必须失败。

校验：`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 五个测试包全绿（`internal/kitllm` 为本版新增）。

 ### v0.4.13 变更

纯注释与文档整理，无任何行为变更，宿主无需改代码。全仓 117 个 Go 文件 +933 / -964，净减 31 行，减的全是重复与空话。

统一后的注释规则（全仓一致，共四类）：

| 位置 | 形式 | 示例 |
| ---- | ---- | ---- |
| 文件头 | `/* <真实文件名> <中文一句话职责> by:Leftyer dt:YYYY-MM-DD */` | `/* kitrepository.go 泛型仓储：查询 / 分页 / 增删改与反射字段缓存 by:Leftyer dt:2024-08-06 */` |
| 符号 | `/* <Symbol> <中文职责> by:Leftyer dt:... */` | `/* GetPage 分页查询，用 COUNT(*) OVER() 一次取总数 by:Leftyer dt:2024-08-06 */` |
| 多行 | `/*` + 续行 ` * ` | `SaveApprovalFlow` / `QueryAuditShadow` |
| 分区横幅 | `/*---------------  中文  ---------------*/` | `/*---------------  数据库  ---------------*/` |

三处硬约束：全仓不再出现 `/**`（301 处收成 `/*`）；不出现行首 `//`，仅保留 `//go:build`、`//go:embed` 两条编译指令；文件头不再写与真实文件名不符的名字（原 `kitRepositorySysUser.go`、`service_sys_*.go` 这类把旧路径抄进注释的 17 个文件头已按真实文件名重写）。

> **2024-08-06 反转**：上面「不再出现 `/**`」一条作废，全仓统一为 `/** */`。上表四类形式的 `/*` 一律读作 `/**`；单星 `/* */` 不再使用，`//` 仍只留 `//go:build`、`//go:embed`（宿主另加 `//go:embed all:frontend/dist`、`/// <reference />`）；JSX 注释写作 `{/** */}`；字符串内的 `/*`（`import.meta.glob` 通配、`eslint` ignores、SQL 注释检查字面量）保持原样。

翻译范围：`internal/*` 360 行英文散文全部中文化（`kitdb` 40 行、`kitfile` 32 行、`kitencryption` 30 行、`kitrepository` 160 行、其余零散），`pkg/morekit` 服务层说明同步中文化。**例外**：`pkg/morekit` 门面层保留 `/* Encryption-Md5 by:Leftyer ... */` 这类「模块-函数名」纯标识标签——它们只重复函数名、语义由被调用的 `internal` 实现承载，翻译过来是重复信息，故不动。

校验：`gofmt -l` 0 报警，`go build ./...`、`go vet ./...` 通过，`go test ./...` 四个测试包（`internal/kitmapper`、`internal/kitrepository`、`internal/kittextedit`、`pkg/unitTest`）全绿。

 ### v0.4.12 变更

`MapperSingle` / `MapperBatch` 原来每转一条就走一遍完整 `copier.Copy`：列表页 200 行要 13.8ms。现在按类型对缓存"同名同型字段对照表"，命中后逐字段直搬，只有遇到类型对不上、指针或结构体字段才回落到 copier。

| 场景（200 行） | 改造前 | 改造后 |
| ---- | ---- | ---- |
| `SysLog` → `SysLogDto` | 13.8 ms / 125801 次分配 | 0.21 ms / 202 次分配 |
| 纯标量结构体 | — | 0.037 ms |

哪些字段走直搬是实测定的，不是猜的：copier 默认对切片、映射就是共享底层数组，所以这两类直搬与它等价；指针它会另开内存，结构体它逐字段递归，这两类一律回落。`db:"-"` 的查询槽位与目标独有字段留零值，与 copier 一致。

新增 `mapper_parity_test.go`：把仓储层全部 14 对实体→DTO 逐个跑直搬与 copier 的 `DeepEqual`，字段用反射填成非零值（含切片），空对空的比对不算数。

 ### v0.4.11 变更

反射层提速：`GetList` / `GetPage` 每扫一行都要重新走一遍结构体字段、重新解析 `db` 标签，行数一多就是纯浪费。改为按 `reflect.Type` 缓存字段索引路径，标签只在首次遇到该类型时解析一次。

| 指标 | 改造前（每行解析） | 改造后（命中缓存） |
| ---- | ---- | ---- |
| 单行组装扫描目标 | 1680 ns | 392 ns |
| 内存分配 | 480 B / 5 次 | 352 B / 2 次 |

约 4.3 倍，与行数无关——缓存的是 `[]int` 索引路径而不是字段值，每行仍按自己的地址取 `Addr()`，行间不会互相覆盖（`TestScanDestinationsReusableAcrossRows` 锁这一点）。

行为不变：内嵌结构体照旧递归展开，`db:"-"` 与无 `db` 标签的字段照旧跳过，列序与改造前逐字一致（`TestDBFieldsMatchesUncached` 拿旧实现做对照）。新增 `field_cache_test.go`。

 ### v0.4.10 变更

宿主 `InitConfig` 里那段 40 行、每个宿主逐字复制一遍的启动流程收进 `morekit.Bootstrap`：开库 → 首次建表写种子 → 同步版本号 → 回填 RBAC 菜单授权 → 注入运行时配置。

```go
res, err := morekit.Bootstrap(morekit.BootstrapConfig{
	DBName:       "moreDaily",
	CacheDirName: domains.CacheDirName,
	DBPassword:   domains.GlobalId,
	Version:      domains.Version,
	Logger:       domains.Logf,
	InitData:     InitDBData, /* 建宿主自有表 + 写种子，nil 表示无 */
})
if err != nil {
	return err
}
domains.DBManager, domains.CachePath = res.DB, res.CachePath
```

| 字段 | 说明 |
| ---- | ---- |
| `DBName` / `CacheDirName` / `DBPassword` | sqlite 库名、AppData 子目录、加密口令 |
| `Version` | 每次启动写入 `sys_dict`，失败只记日志不阻断 |
| `IsOnline` / `EnableShare` / `EnableApproval` | 运行时开关，默认全关 |
| `Logger` | 一次接管 `kitdb` / 仓储 / 管理器三处日志，不再需要宿主 `init()` 里单独设 |
| `BootStateKey` / `RbacStateKey` | 首次初始化与授权回填的标记键，留空走 `application_bootstrap` / `rbac_menu_grant_v1` |
| `InitData` | `func(ctx, db) error`，种子失败直接阻断启动，避免空库被记成"已初始化" |

顺序是硬约束：种子阶段只用传入的 `db`，回填阶段此前必须已 `SetDBManager`。会话性失败（版本同步、授权回填）不阻断，仍按原样只打日志。

 ### v0.4.9 变更

补齐宿主里各自手写的路径与单位工具，宿主可以直接删掉自己的副本。

| 导出 | 语义 |
| ---- | ---- |
| `PathExists(path)` | 路径存在（文件或目录都算），空串与纯空白判否 |
| `DirExists(path)` | 是否为已存在目录，不创建也不清理 |
| `ExpandEnvPath(raw)` | 同时展开 `%VAR%` 与 `$VAR`，未定义变量保持原样（不会被吞成空串） |
| `MB(bytes)` | 字节转 MB，向下取整 |

`FileIsExist` 内部改调 `PathExists`（`internal/kitfile.IsFileExist` 已删），行为不变。

 ### v0.4.8 变更

> 该子包已在 **v0.5.0 移除**，wails 胶水回归 `more-empty` 模板仓；以下内容仅作历史记录，不要再 import。

新增 `pkg/kitwails` 子包，把两个宿主里逐字重复的 wails 胶水下沉（原先两仓各一份 `DefaultBoxService` / `OpenDefaultBox` / `assetHandler`）。

```go
import "github.com/Leftyer/more-kit/pkg/kitwails"

kitwails.Logger = domains.Logf                                    /* 沿用宿主日志文件，不设则走 log.Printf */
app := application.New(application.Options{
	Assets: application.AssetOptions{Handler: kitwails.AssetHandler(assets, func() bool { return domains.IsDebug })},
})
box := kitwails.OpenDefaultBox(app, "/home")
app.RegisterService(application.NewService(kitwails.ManDefaultBoxService(app, box)))
```

| 导出 | 说明 |
| ---- | ---- |
| `Logger` | 日志出口，宿主注入 `domains.Logf` |
| `FileQuery` | 保存框参数（`Message` / `Filter` / `FileName`），字段名与宿主原结构一致 |
| `DefaultBoxService` | `SaveFileBox` / `SelectDirectory` / `OpenInExplorer` / `SetWindowTitle` / `SetWindowSize` / `DefaultBoxControl`，方法名即前端绑定名 |
| `ManDefaultBoxService` / `OpenDefaultBox` | 构造与 1280×800 无边框居中主窗口 |
| `AssetHandler(fs, isDebug)` | 静态资源路由，非调试态把无扩展名路径回落到 `index.html` |

`isDebug` 收的是函数而不是布尔值：宿主在 `application.New` **之后**才有 `app.Env.Info().Debug`，构造期取值会恒为 `false`。

依赖隔离：`pkg/morekit` 的依赖图里 wails 为 0 个包，`pkg/kitwails` 单独 36 个，非 UI 宿主只 import core 时不会被拖进 wails；wails 版本固定 `v3.1.0`，与两宿主一致。注意 `DefaultBoxService` 落在新包后 bindings 路径会变，宿主需要重新 `wails3 generate bindings` 并改 `api.ts` 的 import。

 ### v0.4.7 变更

反射装配与静默失败两处收口，均为内部行为修正，导出 API 不变。

| 位置 | 变更 |
| ---- | ---- |
| `BaseRepository.expandFieldsForInsert` / `expandFieldsForUpdate` | 抽出 `baseEntity(rv)`，去掉恒不成立的 `model == nil` 判断（调用方已提前拦截） |
| `BaseRepository.Add` / `Edit` | 统一走 `baseEntity`，不再各自手写 `FieldByName("BaseEntity").IsValid()` |
| `SysActionService.AddSysAction` | 同组取最大位值时不再吞 `GetList` 错误：查库失败直接返回"计算操作权限位失败"，避免回落到 `BitFlag=1` 与既有权限位重叠 |
| `currentRoleIDs` | 换取用户角色失败时补 `Logger`，不再静默返回空角色集（仍按无权限处理，fail-closed 不变） |

 ### v0.4.6 变更

`WHERE` 构建统一到 `kitrepository.Where`，14 个仓储的 `buildXxxWhere` 从 40–90 行样板降到 5–10 行，净减约 900 行。

| 方法 | 生成的片段 |
| ---- | ---------- |
| `Str(col, v)` / `Eq(col, v)` | `AND t.col = $n`（`Str` 空串跳过，`Eq` 空值也绑定） |
| `Int` / `Int64` | `AND t.col = $n`（非正数跳过，沿用 DTO 的 0=不过滤约定） |
| `In` / `Ints` / `InAny` | `AND t.col IN ($n, $n)`（空列表跳过） |
| `Like` | `AND t.col LIKE $n`，自动补 `%` |
| `Group(fn)` + `OrLike` | `AND (1=0 OR t.a LIKE $n OR t.b LIKE $n )`，组内无条件时不输出 |
| `Between(col, from, to)` | `BETWEEN` / 单端退化为 `>=` / `<=` |
| `Raw` + `Arg` | 原样片段，常用于 `<> 'super_admin'` 这类常量条件 |

`BuildWhere(id, idIn, beginCTime, endCTime, sb)` 签名与输出不变，内部改用 `Where`；需要在它之后继续追加条件时用 `NewWhereFrom(sb, BuildWhere(...))`。新增 `where_builder_test.go` 覆盖占位符顺序与典型仓储片段。

 ### v0.4.5 变更

| 变更 | 说明 |
| ---- | ---- |
| `kitdb.ColumnType` 拆分 | `ColumnTypeOfMeta("number"/"boolean")` 处理列元数据类型名，`ColumnTypeOfValue(v)` 按 Go 值推断；不再用“字符串等于 number”做类型重载 |
| 删除 sqlite 三个转发包装 | `sqliteResult` / `sqliteRows` / `sqliteRow` 只做纯转发，`sql.Rows`、`sql.Row`、`sql.Result` 直接满足 `Rows`/`Row`/`DBResult`，已改为直接返回；`pgRows.Close` 因 `pgx.Rows.Close()` 无返回值仍需保留 |
| 结果集错误不再吞掉 | `Edit` / `Remove` / `BatchRemove` 的 `RowsAffected()` 错误改为返回，不再 `rows, _ :=` 静默当成 0 行 |
| 全仓八进制权限 | `0755` / `0644` / `0600` 统一为 `0o755` / `0o644` / `0o600` |
| 热路径去重复分配 | 头像 MIME 表、`isRoot` 的超级管理员角色集合提到包级变量；`Log` 去掉 `lv/lt` 临时变量 |

 ### v0.4.4 移除

| 已移除 | 替代 |
| ------ | ---- |
| `morekit.ErrSqlEmpty` / `kitrepository.ErrSqlEmpty` | 无任何调用方，需要时用 `ErrEmptyList` 或自定义 error |
| `kitrepository.RegisterCategoryColumns` | `morekit.SetCategoryColumns`（整体替换，持写锁） |
| `kitdb.DBResult.LastInsertId` | 主键统一由 `uuid.NewV7()` 生成，调用方不再回读自增 id |

依赖收敛：`github.com/shirou/gopsutil`（无版本后缀的旧路径）→ `github.com/shirou/gopsutil/v3 v3.24.5`，避免同一二进制同时链接两份 gopsutil 与两份 `wmi` / `go-ole`。

登录上下文 `roles` / `orgs` / `roleNames` / `orgNames` 改为 `slices.Sorted(maps.Keys(...))` 输出，顺序稳定可比对。

 ## License
 MIT – see [LICENSE](LICENSE) for details.

## 发布顺序

跨仓依赖只能按此顺序发版，跳步会导致 `go.sum` 校验失败或前端装到旧包。

1. `more-kit` 打 tag：主模块 `vX.Y.Z`，子模块 `shell/vX.Y.Z`、`http/vX.Y.Z`。
2. `more-api` 打 tag `vX.Y.Z`，它是 `more-web/go.mod` 唯一钉住的版本。
3. `more-web` 执行 `go get github.com/Leftyer/more-api@vX.Y.Z` → `go mod tidy` → 提交推送。
4. `more-ui` 执行 `npm version X.Y.Z` → 推 `vX.Y.Z` tag，GitHub Actions 用 OIDC 直接发 npm。
5. `more-empty` / `more-daily` 执行 `go get github.com/Leftyer/more-kit@vX.Y.Z` 与 `github.com/Leftyer/more-kit/shell@vX.Y.Z`，三端再 `npm i @leftyer/ui@latest`。

发布前本地总闸（需各仓同级目录）：
  pwsh -File more-kit\tools\check-sync.ps1 -IncludeLibs

必须带 `-IncludeLibs`：不带时 `$goTargets` 只含 5 宿主 + `more-stocker`（6 仓），`[5b]` 的 lint 实跑、配置同源断言与 Go 门禁都不覆盖门户与十库；带参才覆盖 16 个 Go 仓。前端门禁的 12 项 `safe-delete` 报错是沙箱清空 dist 的批量删除阈值噪音，用 `npx vite build --emptyOutDir false` 等效验证即可，不要为消除它改门禁脚本。批量替换类改动（模块前缀、命名空间、生成器路径）做完先做两步即时校验再跑总闸：`more-empty\tools\gen-kit-types.ps1` 实跑一次，`check-sync.ps1 -SkipFront -SkipTest` 跑一次静态段——各约半分钟，把「脚本正文被写坏 / 门禁正则漏改」从跑完总闸才发现提前到替换当场发现。

前端依赖升级只跑 `ncu -u -x '@swc/core'`：`@swc/core` 固定 `1.15.47` 是技术钉版，1.16.x 起改为先 materialize 原生绑定到用户安全缓存目录，本机进程 SID 与缓存目录所有者不一致，11 个 `plugin-react-swc` 仓会全部构建失败；升级前须先解决缓存目录所有权，门禁 `[4c]` 有 11 条断言钉死该版本。 by:Leftyer dt:2024-08-06

CI 只覆盖 6 仓：`more-kit`/`more-api`/`more-web` 跑 Go 段，`more-empty`/`more-daily`/`more-ui` 跑前端段，其余 12 仓不补流水线——跨仓总闸要在 18 仓同级目录跑，单仓克隆跑不了；`more-web` 后端要拉私有 `more-api`，CI 里按 `GIT_TOKEN` 条件注入凭据，平台没给密钥就会显式失败。发布门禁仍在本地 `check-sync.ps1 -IncludeLibs`，CI 只做单仓冒烟，不拿没在 CI 上跑绿的 yml 冒充覆盖。 by:Leftyer dt:2024-08-06

本轮发布验收的实测证据（提交号、门禁摘要、遗留判定）见 `more体系-发布验收证据.md`，文件名不带日期，按发布批次归档，与工作报告同目录。 by:Leftyer dt:2024-08-06

## 开发速查

```bash
go build ./... && go vet ./... && gofmt -l .
go test ./...
go test ./pkg/unitTest -v
pwsh -NoProfile -File tools/audit-usage.ps1      # 五源用量审计，产出 report/more-kit-usage-audit.md
pwsh -NoProfile -File tools/check-sync.ps1       # 跨仓不变量门禁（加 -IncludeLibs 纳入十一库）
```

- `pkg/unitTest` 不读 `.env`，需要手动注入 `EnvConfig` 才能跑全量用例
- 子模块 `go.mod` 里的主模块版本要跟主模块同步，否则单独构建子模块会拉到旧版
- 换库测试先删 `<DB_NAME>.db`、`-shm`、`-wal` 三个文件，残留 WAL 会让新库复用旧页
- 改完种子或二进制务必重新构建再启动，否则跑的还是旧二进制
- 头像上限 2 MB（`AvatarMaxBytes`）：后端按 `file.Size` 预检后拒绝，前端同步拦截，不做静默截断
- 产品名唯一来源 `domains.ProductName`，`UniqueID` 统一 `leftyer.<ProductName>`，前端经 `sys_dict` 的 `PRODUCTNAME` 下发

编码红线：`/** */` 块注释，禁 `//` 行注释（仅 `//go:embed`、`//go:build`、`// indirect`、swag `// @`）；禁内联 style；禁废弃属性（`bordered` → `variant`）；代码紧凑，单行 `if` 可省 `{}`，lambda 不换行，非必须的 Promise 加 `void`；三方库固定版本，`@leftyer/ui` 保持 `latest`。 by:Leftyer dt:2024-08-06

## 命名与发布

| 项 | 值 |
| --- | --- |
| 模块 | `github.com/Leftyer/more-kit`（库，不产 exe；示例入口在 `cmd\`） |
| 子模块 | `github.com/Leftyer/more-kit/http`、`github.com/Leftyer/more-kit/shell` |
| 标签 | 主模块 `vX.Y.Z`，子模块带目录前缀：`http/vX.Y.Z`、`shell/vX.Y.Z` |

```bash
go build ./... && go vet ./... && gofmt -l .      # 编译与格式门禁
set CGO_ENABLED=1 & go test ./...                 # 全量单测
GOWORK=off go build ./http/... ./shell/...        # 子模块单独构建

git tag -a v0.3.0 -m "Release v0.3.0"             # 打版本标签
git push origin v0.3.0                            # 推送标签：origin 同时打 GitHub 与 Gitee
git tag -a http/v0.3.0 -m "Release http v0.3.0"   # 子模块标签必须带目录前缀
git push origin http/v0.3.0

GOWORK=off go get github.com/Leftyer/more-kit@v0.3.0   # 发布后对齐子模块：shell 必须跟当期 tag 同版
GOWORK=off go mod tidy                                 # 否则 tidy -diff 与 check-sync 会红
git -C shell commit -am "chore: shell 对齐 v0.3.0"
```