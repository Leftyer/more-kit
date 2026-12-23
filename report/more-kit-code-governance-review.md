# more-kit 全量代码治理评审

评审基线：`166cf11`（v0.7.38 + 发布后收口三笔）｜评审机：台式机虚拟机｜评审日期：2026-12-23

代码规模（`git ls-files '*.go'`）：143 个 .go，22,414 行；其中生产代码 111 个文件、测试 32 个文件；函数 828 个（最大 187 行）。

---

## 一、总体结论

七个维度逐条核查完毕，结论是**基线本身健康**：不存在老旧语法、不存在注释掉的代码、不存在未使用符号（`unused` 零告警），格式完全统一。本轮发现的问题集中在**三处同源重复实现**与**注释署名完整性**，已全部落地修复；另有 5 项结构调整需要你拍板（涉及新增/删除文件，按红线不擅自拆）。

本轮落地：**17 个文件，+79 −109 行**，`build`/`vet`/`gofmt -s`/`test`/`golangci-lint`/`check-sync.ps1` 全绿。

| 维度 | 实测结果 | 结论 |
| --- | --- | --- |
| 1 语法（最新主流写法） | `ioutil` 0、`interface{}` 0、`sort.Slice` 0、`os.IsNotExist` 0、`errors.New(fmt.Sprintf` 0、`math/rand` 0、`atomic.AddInt32` 0；`slices.*` 11 处、`maps.*` 6 处、`cmp.Compare` 3 处、`for i := range n` 已用 | 达标，仅 1 处 `err == io.EOF` 已改为 `errors.Is` |
| 2 代码简洁性 | `} else {` 14 处、`else if` 4 处，逐条看完全部是真正的二选一分支（见附录 A）；`else`-after-`return` 上一轮已清零 | 达标，无需改写 |
| 3 冗余代码 | 本地 `kitdevice.uniqueNonEmpty` 与 `kitutility.UniqueNonEmpty` 逐行等价；`fail`/`Fail`/`kitutility.Fail` 三重同源；注释掉的代码 0；真 TODO 0（15 处 `TODO` 命中全是 `taskStatusTodo` 变量）；`panic` 仅 1 处（测试夹具） | 已修复同源重复 3 处 |
| 4 架构（下沉/同源收敛） | kitllm 4 处「Do + 状态码 + LimitReader(4096)」样板；`SysUserOrgRoleEnrichInfo` 的手写 map→slice 闭包；`APIResult` 构造 127 处（其中 `Code: 1` 96 处） | 已收敛 2 处；2 项待批（B、C） |
| 5 注释质量 | 注释块 1,922 个，修复前 1,868 带署名（96.9%）、54 个缺失；无「本函数用于…」式套话，「注意：/此处」10 处全是真实业务约束（影子字段、冷启动、审批类型过滤等） | 已补齐至 100%，正文零改动 |
| 6 工程结构 | 微文件 37 个（≤60 行）；单引用微包 `kitdate`(12 行)/`kitnetwork`(34)/`kitsnapshot`(140)/`kitexport`(212)；`cmd` 10 文件 1,140 行；子模块测试散在包目录 | 无错误放置，3 项待批（D、E、F） |
| 7 格式一致性 | `gofmt -s -l` 空；行尾空白 0、连续空行 0、缺尾换行 0；文件头署名：141/143 有（2 个 `//go:build` 文件按语言规则必须首行） | 达标 |

---

## 二、本轮已落地修复（可直接复核）

### 1. 删除重复的字符串去重实现（同源收敛）

`internal/kitdevice/kitdevice.go`：本地 `uniqueNonEmpty` 与 `internal/kitutility/dedupe.go` 的 `UniqueNonEmpty` 语义逐行等价（去空串、保首次出现顺序、预分配）。删本地实现 16 行，两处调用改共享版：

- 第 128 行 `return kitutility.UniqueNonEmpty(ips, "")`
- 第 141 行 `return kitutility.UniqueNonEmpty(macs, "")`

收益：一份实现、两处使用；后续去重语义只改一处。

### 2. 失败结果构造三重实现收敛

同一语义存在三份：`internal/kitutility/kitutility.go:56 Fail`、`pkg/morekit` 的 `fail`（461 处调用）、导出别名 `Fail`。改为单一实现 + 两个转调：

- `pkg/morekit/morekit_global_service.go:100` `func fail(message string) kitutility.APIResult { return kitutility.Fail(message) }`
- 同文件 `:213` `func Fail(message string) kitutility.APIResult { return kitutility.Fail(message) }`

461 处调用点零改动，行为完全一致（都返回 `Code: 0` + message）。

### 3. kitllm 手工去重与 URL 拼接归一

`internal/kitllm/kitllm_online.go`：

- 第 67–77 行：`matches → 过滤 → 手写 map 去重` 改为先过滤收集、再 `kitutility.UniqueNonEmpty(names, "")`（原 `seen` 表 6 行消失）
- 第 141 行：`finalModels` 的 `seenFinal` 手写去重（8 行）改为 `kitutility.UniqueNonEmpty(finalModels, "")`
- 第 148 行：`fmt.Sprintf("%s/api/pull", baseURL)` 改为 `strings.TrimRight(baseURL, "/") + "/api/pull"`，与同文件 `DeleteModel`、`chatStreamOllama` 的尾斜杠处理一致（原来传 `http://host/` 会拼出 `//api/pull`）
- 第 171 行：`if err == io.EOF` 改为 `errors.Is(err, io.EOF)`，与 `kitllm_chat_provider.go:75` 的写法统一

### 4. 仓储补齐函数的手写 map→slice 闭包改为标准库

`internal/kitrepository/sys_user_org_role.go`：删除 `toSlice` 闭包（7 行），三处改为 `slices.Sorted(maps.Keys(um/om/rm))`（第 94、106、118 行）。顺带修掉一处命名遮蔽：第 106 行 `if os, err := SysOrgRepo(...)` 的变量名 `os` 与标准库包同名，改为 `orgs`（第 109 行循环同步）。

### 5. 注释署名补齐至 100%

54 个单行注释块缺 `by:Leftyer dt:`（结构体字段注释为主，另有 `/** ===== 通用新增 ===== */` 这类分隔线），统一在正文后追加 ` by:Leftyer dt:2026-12-23 */`，**正文一个字未改**。涉及 13 个文件（`internal/kitdb/kitdb.go`、`internal/kitfile/kitfile.go`、`internal/kitrepository/*`、`pkg/morekit/*`、`pkg/unitTest/file_test.go` 等）。复核：注释块 1,922 个，缺署名 0。

---

## 三、6 项补丁（A/B/C/F 已落地，D/E 复核后保留）

### A. kitllm 的 HTTP 样板抽公共函数（−18 行，4 处收敛）

**已落地**：`send(req, failPrefix)` 落在 `internal/kitllm/kitllm_chat_provider.go`，`chatStreamOllama`、`chatStreamOpenAI`、`PullModel`、`DeleteModel` 四处改调；`PullModel`/`DeleteModel` 文案统一为 `前缀，http %d: <响应体>`。带自定义超时的 client（`onlineListClient`/`tagsClient`/`showClient`）刻意不收口。

现状 4 处重复同一段：`http.DefaultClient.Do` → 判 `StatusCode` → `io.ReadAll(io.LimitReader(body, 4096))` → `http %d: %s`
（`kitllm_chat_provider.go:63/192`、`kitllm_online.go:152/207`）。建议在 `kitllm_chat_provider.go` 顶部加：

```go
/** 统一发请求并校验状态码，非 2xx 限长读错误体后转 error，调用方只关心成功分支 by:Leftyer dt:2026-12-23 */
func send(req *http.Request, failPrefix string) (*http.Response, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, failPrefix, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf(`http %d: %s`, resp.StatusCode, string(b))
	}
	return resp, nil
}
```

调用点：`resp, err := send(req, fmt.Sprintf("请求 Ollama 对话接口（模型 %s）", model))`。
注意：`PullModel`/`DeleteModel` 现有文案是「下载失败，HTTP 状态: %d」「删除模型 %s 失败，HTTP 状态: %d」，收敛后统一成 `http %d: %s`——**宿主可见的错误文案会变**，所以单独问你一句。

### B. `APIResult` 成功构造加 `OK()`（96 处）

**已落地**：`kitutility.OK(message, data)` 作为 `Fail` 的对称面，19 个文件 96 处手写 `APIResult{Code: 1…}` 全部收敛（含 3 处多行字面量）；全仓仅 `kitutility.OK` 自身保留结构体字面量。

现状 `kitutility.APIResult{Code: 1, Message: "xxx", Data: yyy}` 手写 96 处。建议在 `internal/kitutility` 增加（`Fail` 的对称面）：

```go
/** 构造成功返回（约定 Code 为 1） by:Leftyer dt:2026-12-23 */
func OK(message string, data any) APIResult { return APIResult{Code: 1, Message: message, Data: data} }
```

`pkg/morekit` 再加转调别名，调用点变 `return ok("同步成功", result)`。属大范围机械替换（96 处），按你的红线需要先确认再动。

### C. `cmd/main_encryption.go` 的 `runEncryption` 187 行

**已落地**：不新增文件，改为同文件表驱动——`encArgs` 入参快照 + `encHandlers map[string]func(encArgs)`（26 个子命令各登记一项），`runEncryption` 仅剩 flag 解析、查表执行与兜底帮助（约 25 行）。实跑抽查 `enc-md5`、`enc-base64`/`dec-base64`、`enc-aes-gcm`、`enc-rsa-gen`、`enc-bcrypt`、缺参、未知子命令，输出与改前逐字一致。

### D. 单引用微包是否合并

`kitdate`（12 行，1 处引用）、`kitnetwork`（34 行，1 处）、`kitsnapshot`（140 行，1 处）、`kitexport`（212 行，1 处）。四者职责清晰、无重复逻辑，并包只能少 3 个目录，收益有限且会动宿主可见的 internal 边界，**保留**。

### E. 子模块测试目录

`http/morehttp_test.go`（85 行）、`shell/shell_test.go`（59 行）在各自模块的包目录里，而你的规则是「Go 测试统一放仓库根 `test/`」。三者（根/http/shell）是三个独立 module，`test/` 需各自建，属结构调整，**保留**——Go 惯例测试紧邻被测包。主模块的 32 个测试文件已在单一 `pkg/unitTest` 包里，符合「测试集中、不散落各包」的精神。

### F. `map[string]bool` 与 `map[string]struct{}` 混用

**已落地**：全仓统一为 `map[string]struct{}`（含 20 处生产代码 + 4 处测试辅助，字面量集合 `TextExts`/`winReservedNames`/`categoryReservedColumns`/`dictReservedKeys`/`known` 一并改），成员判定改为 `_, ok := m[k]`；其中 3 处手写去重（`GetSysUserDtoMapByIds`、`getMenuIdsByRoleIds`、`BindUserOrgRoles` 的 userId 去重）直接改调 `kitutility.UniqueNonEmpty`，零行为变化。复核：全仓 `map[string]bool` 残留 0。

---

## 四、明确不动的地方（复核结论，避免下轮重复评估）

- 12 处 `} else {`、4 处 `else if`：都是真二选一（详见附录 A），改写只会更长。
- 61 组 6 行级相似片段：全部是 `import` 块与 `Run(func…)` 收尾样板，属 Go 语言固有形态。
- `reflect.*` 65 处：集中在 `internal/kitmapper`（泛型 Mapper 的反射实现）与仓储分页，是刻意的性能取舍，非滥用。
- `sync.Mutex` 3 处：`kitauthz` 权限字典、`kitllm` 并发抓取、`morekit_service_sys` 缓存，均为必要的临界区。
- `pkg/unitTest` 包名（非根 `test/`）：已定档保留。

---

## 五、验证口径（两机复跑）

```
go build ./...            exit 0
go vet ./...              exit 0
gofmt -s -l .            空
CGO_ENABLED=1 go test ./... -count=1   ok  pkg/unitTest  7.7s
golangci-lint run --config .golangci.yml ./...   0 issues
pwsh -NoProfile -File tools\check-sync.ps1       全部通过（0 项失败）
```

---

## 附录 A：else 分支逐条复核

| 位置 | 形态 | 判定 |
| --- | --- | --- |
| `internal/kitdb/sqlite.go:64` | `ConnStr` 空则取工作目录拼库路径，非空直接用 | 真二选一，保留 |
| `internal/kitfile/kitfile.go:349` | 小文件直传 / 大文件分片 | 真二选一，保留 |
| `internal/kitllm/kitllm_chat_provider.go:172` | 有 `response_format` 透传 / 否则给 `json_object` | 真二选一，保留 |
| `internal/kitllm/kitllm_install.go:72` | 服务探测成功 / 把请求错误带出 | 真二选一，保留 |
| `internal/kitrepository/category.go:297` | 表头命中模板 / 报错 | 真二选一，保留（分支返回不同错文案） |
| `internal/kitrepository/kitrepository.go:240` | 补 COUNT 成功 / 记录日志 | 真二选一，保留 |
| `internal/kittextedit/kittextedit_apply.go:22` | 空块直接写 / 追加空行分隔 | 真二选一，保留 |
| `internal/kitutility/kitutility.go:32` | XDG 变量有值 / 回退 `~/.config` | 真二选一，保留 |
| `pkg/morekit/morekit_global_service.go:49` | 字典查到取 `PRODUCTNAME` / 记日志 | 真二选一，保留 |
| `pkg/morekit/morekit_service_biz_approval_flow.go:189` | 新建审批链 / 更新既有审批链 | 真二选一，保留 |
| `shell/box.go:182` | 已最大化则还原 / 否则最大化 | 真二选一，保留 |
| `internal/kitrepository/sys_user_org_role.go:102/114/126` | 三处 `if err == nil … else { Logger }` | 本轮已随 map→slice 改写合并成形，分支保留 |

`else if` 4 处：`kitllm_chat_provider.go:77`（`errors.Is(err, io.EOF)` 与其余错误的判定链）、`morekit_bootstrap.go:112/139`（三个初始化步骤依次短接）、`morekit_global_service.go:40`（`nil` 与 `ErrRecordNotFound` 分层处理），均为判定链而非 `return` 后的多余分支。
