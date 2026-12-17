# more 体系 golangci-lint 债盘点（2026-12-17 第四轮）

## 一、口径

- 工具：`golangci-lint v2.16.0`（`C:\Users\Administrator\go\bin\golangci-lint.exe`）
- 配置唯一真源：`more-kit\.golangci.yml`，各仓若自带同名配置必须与之字节一致
- 启用检查器：staticcheck、gocritic、goconst、modernize、unconvert、unparam、ineffassign、misspell + gofmt(simplify)、goimports
- 关键参数：`goconst.min-occurrences: 5`、`min-len: 3`；`unparam.check-exported: false`；`issues.max-issues-per-linter: 0`、`max-same-issues: 0`
- 实跑：逐仓串行 `golangci-lint run --config <kit>\.golangci.yml --timeout 10m ./...`（golangci-lint 带并行锁，不能并发）
- 范围：16 个 Go 仓；`more-web` 无 Go 代码，不参与

## 二、本轮起点与现状

| 仓 | 本轮起点 | 现在 | 处置 |
| --- | --- | --- | --- |
| more-kit | 0 | 0 | 配置真源 |
| more-api | 1 | 0 | goconst：Schema 键 `` `type` `` 8 处 → `keyType` 常量 |
| more-daily | 1 | 0 | unparam：测试辅助 `writeSized` 恒被丢弃的返回值删除 |
| more-empty | 0 | 0 | — |
| more-stocker | 20 | 0 | goconst 8 + unparam 12，见第三节结构性处置 |
| more | 19 | 0 | goconst 17（`查询成功`/`获取成功`/`.moreproj`/`.more`/`windows`/`error`/图标名 → 常量块）+ unparam 2（`buildSQL` 死 error、`wsRemoteHead` 死 error） |
| more-tool | 0 | 0 | — |
| more-book | 1 | 0 | goconst：`获取成功` 9 处 → `msgGot` 常量 |
| more-coder | 70 | 0 | goconst：协议键/提示词/工具名 27 个常量集中到 `domains/agent/orchestrator.go` 常量块 |
| more-language | 0 | 0 | — |
| more-project | 0 | 0 | — |
| more-education | 0 | 0 | — |
| more-confucianism | 0 | 0 | — |
| more-business | 0 | 0 | — |
| more-Artint | 0 | 0 | — |
| more-resource | 1 | 0 | goconst：`查询成功` 5 处 → `msgQuery` 常量 |
| **合计** | **113** | **0** | 无按路径豁免生产代码 |

## 三、more-stocker 的结构性处置（本轮唯一非机械整改）

`unparam` 的 `check-exported` 只对可被导入的包生效；`package main` 里的导出方法仍会被检查。more-stocker 是十八仓里唯一把窗口/导出服务直接写在 `main` 包中的仓，因此 9 个“`ctx` 未使用”（Wails 绑定方法惯例形参）无法靠配置压掉。

处置按“同源于 more-empty/more-book”的方向做，而不是豁免路径：

1. 服务下沉：`DefaultBoxService`、`FileQuery`、`ExportService` 从 `main` 迁到 `domains/managers`，与其余十五仓位置一致。
2. 骨架同源：`main.go` 改走 `moreshell.Run`（`BeforeRun` 初始化配置、`Mount` 建窗并注册窗口服务、`BeforeExit` 释放业务库与公共库连接），删除本地 `assetHandler`/`singleInstance` 手写逻辑。
3. 实现同源：窗口与文件对话框全部委托 `more-kit/shell`；导出类型改为 `morekit.ExportColumn/ExportRequest/ExportResult/ExportFormatInfo` 别名，删掉本地约 180 行重复的 Excel/CSV/JSON/SQL 构建与写盘代码，导出实跑走 `morekit.ExportFormats/Export/ExportAndSave`。
4. 其余两条：`buildSQL` 死 error 随重复实现一并消失；`fetchRank` 恒被丢弃的 `int` 返回值、`get` 恒为同一值的 `referer` 形参直接删除。
5. 依赖补同源：`go.mod` 补 `github.com/LeftyerPro/more-kit/shell`；其余十五仓早已依赖。
6. 前端随之对齐：`wails3 generate bindings` 重生成，bindings 由扁平 `bindings/moreStocker` 变为按包路径 `bindings/moreStocker/domains/managers`，`HeaderLayout.tsx`、`Home.tsx`、`Login.tsx` 三处 import 同步；`Login.tsx` 的 `orgList: null` 按新模型改为 `[]`；`npx tsc --noEmit` 0 错误，`npx vite build` 通过。

## 四、配置与门禁变更

- `more-kit\.golangci.yml`：新增 `unparam.check-exported: false`（理由写进注释：导出签名由 Wails 绑定与领域包契约决定，未导出函数仍全量检查）。其余项未放宽。
- `more-kit\tools\check-sync.ps1`：新增 `[5b] 静态检查门禁`
  1. `golangci-lint` 存在性断言（缺失时给出 `go install ...@v2.16.0` 提示）；
  2. `$goTargets` 内每个自带 `.golangci.yml` 的仓与 more-kit 做 `-ceq` 字节比对，防某仓偷偷放宽；
  3. 逐仓串行实跑，断言 `0 issues`。

## 五、证据与复跑

- 盘点汇总：`C:\Works\Store_999_Temp\lint-final7.log`（16 行 `exit=0|issues=0`，末行 `LINT-DONE`）
- 逐仓明细：`C:\Works\Store_999_Temp\lintq-<repo>.log`
- 门禁输出：`C:\Works\Store_999_Temp\gate-final8.log`
- 复跑单仓：
  `golangci-lint run --config C:\Works\Store_002_Code\more-kit\.golangci.yml --timeout 10m ./...`
- 复跑门禁：
  `pwsh -File C:\Works\Store_002_Code\more-kit\tools\check-sync.ps1 -IncludeLibs`