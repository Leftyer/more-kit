【强制编码规则优先声明】
本轮所有修改必须遵守《编码规则-合并版》（随附文件），规则优先级最高。规则与本话术冲突时，以规则为准。
只修改本话术点名的文件；未点名文件不做全量风格迁移。本轮触碰文件内新增或修改的代码必须符合规则；已有 // 行注释若在本轮被修改到，改为 /* */，未触碰行不主动改。
本仓库（more-kit）是纯 Go 库：无 package.json、无前端 src/、无 bindings/。规则第 0/3~12/14~15/19 章中仅前端适用的条目在本仓库不执行；第 0.5、1、2、13、16.2、17、18.1/18.2/18.13/18.17/18.18、20 章强制执行。

【范围裁决，必须执行】
1. 上一话术中点名的 services.go、UserInfoView.tsx、Home.tsx、RoleInfoView.tsx、MenuInfoView.tsx、ExportPlugin.tsx、src/menu/、usePage、Login.tsx、auth.ts、AppState.tsx 等前端文件不在 more-kit 仓库中，全部跳过并单列说明，不在本仓库寻找替代文件。
2. go.mod 已是 go 1.27，依赖列表与 go.sum 正常，不做改动；规则 0.1 的 "latest" 仅约束 package.json，对 Go 模块不适用，禁止把 go.mod 依赖改成伪版本。

【扫描结论（已完成，执行前先核对）】
- go.mod: go 1.27，require/indirect 完整，go.sum 存在。
- 全仓 90 个 Go 文件文件头均有 /* 用途+作者+日期 */，无需补头。
- grep "interface{}|io/ioutil|math/rand|sort.Slice|strings.Title" = 0 命中。
- 无超 120 字符行；无旧式 for i := 0 循环；无 errors.As 类型断言需迁移。
- 问题集中区：pkg/morekit 门面文件、kitllm_online、kitfile、kitrepository/category.go、.golangci.yml。

【问题 1：category.go 注释与错误文案（行为不变）】
1.1 internal/kitrepository/category.go 的 126-128、328-330、353-355 行等全部 // 横幅注释改为 /* 段落名 */ 单行块注释；本轮触碰到的其它 // 注释一并转换。//go:build 类保留。
1.2 category.go 第 209 行 fmt.Errorf("Excel 没有工作表") 首字母大写触发 ST1005，当前靠 .golangci.yml 的 staticcheck 排除项绕过：改为小写开头错误文案（如 fmt.Errorf("excel 没有工作表")，或改为 "excel file has no sheets"），并删除 .golangci.yml 中 path: internal/kitrepository/category.go 的 staticcheck ST1005 排除块。禁止保留排除项绕过。

【问题 2：错误包装（行为不变，量大分批执行）】
2.1 全仓 62 处裸 `return err` 必须包装为 fmt.Errorf("上下文: %w", err)。定位命令：grep -Rn "return err$" --include="*.go" internal cmd pkg/morekit | grep -v _test
分布（执行时按文件分批，先大后小）：
- internal/kitfile/kitfile.go（20 处）
- internal/kitllm/kitllm_chat_openai.go（8 处）
- internal/kitllm/kitllm_chat_ollama.go（7 处）
- internal/kitrepository/kitrepository.go（6 处）
- internal/kitllm/kitllm_online.go（4 处）
- internal/kitfile/kitfile_atomic.go（4 处）
- internal/kittextedit/kittextedit_validate.go（3 处）
- internal/kitrepository/category.go（3 处）
- internal/kitllm/kitllm_loaded.go、internal/kitencryption/kitencryption.go、internal/kitdb/kitdb_exec.go（各 2 处）
- cmd/main_kitrepo.go（1 处）
包装文案写业务上下文（如 "读取 excel 行 %d: %w"、"删除文件 %s: %w"），禁止 "wrap err" 这类无信息文案，禁止连续双层包装同一路径上已带上下文的错误（同一错误路径只包一层）。

【问题 3：morekit.go 门面拆分（行为不变）】
3.1 pkg/morekit/morekit.go 共 3729 行（28 个类型别名 + 309 个转发函数），违反规则 2.9（>500 行必须拆分）。按业务域拆为 pkg/morekit/ 下多文件：morekit_date.go、morekit_db.go、morekit_device.go、morekit_encryption.go、morekit_excel.go、morekit_export.go、morekit_file.go、morekit_llm.go、morekit_repository.go、morekit_utility.go 等，与 internal/ 的 kit* 业务域一一对应；拆分只移动声明、不改任何函数体与导出名，package 名保持 morekit，对外 API 零变化。
3.2 拆分后每文件必须有 /* 文件说明 + 作者 + 日期 */ 文件头，且行数 ≤ 500。

【问题 4：kitllm_online.go 修复（行为不变）】
4.1 第 61 行魔法数 10（列表上限）出现 3 次（61、63、64 附近 len/切片），提取为文件级 const onlineModelLimit = 10 并注释业务语义（"ollama.com 在线列表最多展示的模型条数"）。
4.2 "https://ollama.com" 基址在 kitllm_install.go:22、kitllm_online.go:34、kitllm_online.go:80 出现 3 次：提取为共享 const（建议放 kitllm 包唯一文件级 const，如 ollamaBaseURL），三处拼接引用。
4.3 User-Agent "Mozilla/5.0 (Windows NT 10.0; Win64; x64)" 在 kitllm_online.go:39、82 出现 2 次：提取为 const onlineUserAgent；如全包还有第三处则一并替换。
4.4 第 73-75 行 sync.WaitGroup 使用 wg.Add(1) + go func(n string) 闭包传参：Go 1.27 下改为 wg.Go 写法（for name := range baseModels { wg.Go(func() { ... }) }），变量名直接用循环变量，删除闭包传参。注意 mu.Lock/mu.Unlock 与 sem 信号量逻辑保持等价。
4.5 第 75 行起的 goroutine 内部必须补 defer recover()：捕获后用带堆栈的日志（log.Printf 或包内 Logger，附 model 名与 runtime/debug.Stack()），并将该模型按原名单模型回退逻辑写入 finalModels（与 HTTP 失败分支同语义），保证 wg.Wait 正常返回。
4.6 若上述改动后 sem 信号量与 wg.Go 语义冲突（sem <- struct{}{} 在 goroutine 内），调整为 goroutine 首行获取、defer 释放，行为不变。

【问题 5：崩溃防线（行为不变）】
5.1 cmd/main.go 是 CLI 服务入口：入口 dispatch 处补 defer recover()，捕获后打印带堆栈错误并以非零码退出，防止任何 handler panic 直接崩掉进程且无日志。
5.2 排查 internal/ 其余 go func（grep -Rn "go func" --include="*.go" internal cmd），凡可能 panic 的 goroutine 一律补 defer recover() + 带堆栈日志；仅 kitllm_online.go:75 已确认缺失，其余如无则输出"已检查、无缺失"。

【问题 6：golangci-lint 配置补齐（行为不变）】
6.1 .golangci.yml 当前只启用 misspell，违反规则 2.12/2.13。version "2" 格式下 linters.enable 补：gosimple、gocritic、goconst、modernize、unconvert、unparam、ineffassign、lll。
6.2 goconst 配置 min-occurrences: 3、min-len: 3；modernize 配置 enable-all: true（若新版配置结构不同，按其文档字段写，禁止臆造不存在的字段）。
6.3 配置完成后运行 golangci-lint run，新增告警按本规则修复；确属误报的用该 linter 的 issue 级排除并写 /* 原因 */，禁止大面积排除。

【问题 7：旧任务核对（只核对，不执行）】
7.1 上一话术的"已完成旧任务"清单（registryOrphan 提取、InitConfig 设备 ID、loadBootstrap 精简、前端样式提取等）在 more-kit 中均无对应文件，确认全部不适用并单列，不做任何查找替代。

【验收与门禁】
1. gofmt -s -l .（输出为空）；go vet ./...；golangci-lint run 通过（或仅剩已写明原因的误报排除）。
2. go build ./...；GOOS=windows go build ./...；GOOS=linux go build ./...；go test ./... 全部通过。
3. 强制 grep 自检：
   grep -Rn "interface{}" internal cmd pkg → 0 命中；
   grep -Rn "^\s*//" --include="*.go" internal cmd pkg（排除 //go:）→ 本轮修改文件内 0 命中；
   grep -c "return err$" 本轮修改文件 → 0（除测试文件）；
   pkg/morekit/ 每个文件 wc -l ≤ 500；
   grep "https://ollama.com" → 只命中 const 定义处。
4. 失败时报告失败命令与原因；不要为了通过改业务逻辑、删测试、删类型。

【输出要求】
1. 先输出「范围扫描结果」：确认无前端/bindings 文件、上一话术点名文件不适用清单。
2. 再输出「本轮改动文件清单」与「问题编号 → 文件 → 完成/跳过 + 原因」映射。
3. 逐文件输出完整内容或 unified diff；分文件不截断；过长按「第 N 批 / 共 M 批」分批，每批标注文件清单，全部输出完再结束。
4. 本轮全部改动标注「行为不变」；若执行中发现必须改行为的点，单独列出并说明原因，等待确认后再动。
5. 问题 2（62 处 return err）按文件分批输出，每批列出该文件所有包装点与最终文案。
6. 不改未点名文件；不输出无关重构建议。
