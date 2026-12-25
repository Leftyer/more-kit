<#
check-sync.ps1 防漂移总闸：五宿主关键不变量 + 十一库薄壳契约 + 门禁一遍过
脚本放在 more-kit/tools 下，工作区根目录即其上一级
用法：pwsh -File more-kit\tools\check-sync.ps1 [-SkipFront] [-SkipTest] [-IncludeLibs]
  -IncludeLibs 额外对 L3 门户与 L2 十库跑 Go 与前端门禁（较慢，发布前跑一遍）
约定：读取文件一律走 ReadText，禁止裸 Get-Content。
原因是 Windows PowerShell 5.1 的 Get-Content -Raw 在无 BOM 的 UTF-8 文件上按 ANSI 解码，
中文会变乱码，JSON 解析与中文正则随之失败；ReadText 用 .NET 显式 UTF-8，两个版本行为一致。
#>

param([switch]$SkipFront, [switch]$SkipTest, [switch]$IncludeLibs)

$ErrorActionPreference = 'Stop'
<# 硬性要求 pwsh 7+：本脚本无 BOM 且含中文，Windows PowerShell 5.1 会按 ANSI 解码直接 parse error，
   在 5.1 上跑出来的红是假红（曾有人靠临时 BOM 副本绕过）；这里 fail-fast 指引用错工具 by:Leftyer dt:2026-12-23 #>
if ($PSVersionTable.PSVersion.Major -lt 7) { throw 'check-sync.ps1 需要 PowerShell 7+，请用：pwsh -NoProfile -File more-kit\tools\check-sync.ps1' }
$root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$repos = @('more-kit', 'more-api', 'more-web', 'more-empty', 'more-daily')
<# L2 子库十仓 + L3 门户，薄壳契约同源 #>
$libRepos = @('more-tool', 'more-book', 'more-coder', 'more-language', 'more-project', 'more-education', 'more-confucianism', 'more-business', 'more-artint', 'more-resource')
$portalRepos = @('more') + $libRepos
<# 独立产品仓：只跟日期/署名、Go 与前端门禁，不受薄壳契约约束（自建 application.New 引导） #>
$productRepos = @('more-stocker')
$script:bad = 0

function Check($name, $ok, $detail) {
    if ($ok) { Write-Host ("  [PASS] " + $name) -ForegroundColor Green }
    else { Write-Host ("  [FAIL] " + $name + " -> " + $detail) -ForegroundColor Red; $script:bad++ }
}

# 统一 UTF-8 读取，PS 5.1 与 pwsh 7 行为一致
function ReadText([string]$path) {
    return [System.IO.File]::ReadAllText($path, [System.Text.UTF8Encoding]::new($false))
}

function Get-Sources($repo, $patterns) {
    <# 逐层剪枝：旧写法把 node_modules 整棵枚举再过滤，十八仓串跑要十几分钟；
       剪枝后结果集一致，单次门禁由 20 分钟降到 2 分钟以内 by:Leftyer dt:2024-08-06
       build/ 与 docs/ 是 wails 脚手架与 swag 生成物，不属手写代码，一并剪枝 by:Leftyer dt:2024-08-06 #>
    $skip = '\\(node_modules|bindings|dist|wwwroot|build|docs|vendor|\.git)$'
    $dirs = [System.Collections.Generic.List[string]]::new()
    $pending = [System.Collections.Generic.Queue[string]]::new()
    $pending.Enqueue((Join-Path $root $repo))
    while ($pending.Count -gt 0) {
        $cur = $pending.Dequeue()
        if (-not (Test-Path -LiteralPath $cur)) { continue }
        $dirs.Add($cur)
        try { foreach ($d in [System.IO.Directory]::EnumerateDirectories($cur)) { if ($d -notmatch $skip) { $pending.Enqueue($d) } } } catch { }
    }
    foreach ($p in $patterns) {
        foreach ($dir in $dirs) { try { foreach ($f in [System.IO.Directory]::EnumerateFiles($dir, $p)) { [System.IO.FileInfo]::new($f) } } catch { } }
    }
}

# 执行原生命令并合并 stderr：PS 5.1 会把原生命令的 stderr 变成错误流，配合 Stop 会直接中断脚本
function Native([scriptblock]$cmd) {
    $prev = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try { & $cmd } finally { $ErrorActionPreference = $prev }
}
<# 绑定自愈：wails3 生成的 bindings 不入库（母本 .gitignore 即如此），新机器检出后目录为空或停留在旧布局，
   tsc 必红。这里在跑前端门禁前重生成一次，使同一份代码在任何机器上首次跑也全绿 by:Leftyer dt:2026-12-24 #>
function Ensure-Bindings([string]$repo) {
    <# 一律重生成：bindings 的结构跟随 Go 包路径，检查存在与否挡不住旧布局残留（换机器检出旧目录即误绿） #>
    $dir = Join-Path $root "$repo\frontend\bindings"
    $wails = Join-Path $env:USERPROFILE 'go\bin\wails3.exe'
    if (-not (Test-Path -LiteralPath $wails)) { $wails = 'wails3' }
    $prevWork = $env:GOWORK
    $env:GOWORK = 'off'
    Push-Location (Join-Path $root $repo)
    try { Native { & $wails generate bindings -clean -ts *> $null } | Out-Null; $code = $LASTEXITCODE } finally { Pop-Location; $env:GOWORK = $prevWork }
    return ($code -eq 0 -and (Test-Path -LiteralPath $dir))
}

# 读取自检：中文读不出来就直接停，避免后续断言静默误判
$probeReadme = Join-Path $root 'more-empty\README.md'
if (-not (Test-Path -LiteralPath $probeReadme)) {
    Write-Host "  [FAIL] 探测文件缺失：more-empty\README.md" -ForegroundColor Red
    exit 1
}
if ((ReadText $probeReadme) -notmatch '发布顺序') {
    Write-Host "  [FAIL] 中文读取异常：ReadText 未能正确读出 UTF-8 中文，请检查是否混入裸 Get-Content" -ForegroundColor Red
    exit 1
}

Write-Host "`n[0] 环境前置（换机器首次跑就要对上，缺一项必红）" -ForegroundColor Cyan
<# 私有模块规则必须同时覆盖两个远端域名：GONOPROXY 少写 github 时 go get -u 会落到公共代理，
   代理取不到新提交即回报 invalid version；GONOSUMDB 少写 github 则卡在 sumdb 校验 by:Leftyer dt:2026-12-24 #>
$goNoProxy = @((Native { & go env GONOPROXY }) -split ',')
$goNoSumdb = @((Native { & go env GONOSUMDB }) -split ',')
Check 'go env 私有模块跳过代理（gitee + github）' (($goNoProxy -contains 'gitee.com/Leftyer/*') -and ($goNoProxy -contains 'github.com/Leftyer/*')) ($goNoProxy -join ',')
Check 'go env 私有模块跳过 sumdb（gitee + github）' (($goNoSumdb -contains 'gitee.com/Leftyer/*') -and ($goNoSumdb -contains 'github.com/Leftyer/*')) ($goNoSumdb -join ',')
<# 这些仓的 main.go 写 go:embed all:frontend/dist：目录不存在 go build 直接失败，
   产物不入库但目录必须留占位，否则新机器检出后连编译都过不去 #>
foreach ($repo in @('more-empty', 'more-daily', 'more-stocker', 'more', 'more-artint', 'more-book', 'more-business', 'more-coder', 'more-confucianism', 'more-education', 'more-language', 'more-project', 'more-resource', 'more-tool', 'gdfkit')) {
    Check "$repo dist 占位入库" (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\dist\.gitkeep")) 'frontend/dist/.gitkeep 缺失，检出后 go build 必红'
    <# vite build 会清空 outDir，只有 public 下的占位会随产物一起复制回 dist；缺了它每次构建后工作区都会多出一条删除记录 #>
    Check "$repo public 占位随构建复制" (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\public\.gitkeep")) 'frontend/public/.gitkeep 缺失，构建后 dist 占位被删、换机器再跑必脏'
}

Write-Host "`n[0b] Windows 构建默认开启 CGO（本地库是 SQLCipher，关掉 cgo 编出的是 stub，起进程就 FATAL）" -ForegroundColor Cyan
<# wails3 官方模板把 CGO_ENABLED 默认写成 0，本项目打开库要换钥，只有 cgo 版驱动才能工作；
   默认 0 时 wails3 dev/build 都能编译成功，但运行时报 "go-sqlite3 requires cgo to work. This is a stub"
   然后 [FATAL] 初始化失败，表现就是"双击起不来" by:Leftyer dt:2026-12-25 #>
foreach ($repo in @('more-empty', 'more-daily', 'more-stocker', 'more', 'more-artint', 'more-book', 'more-business', 'more-coder', 'more-confucianism', 'more-education', 'more-language', 'more-project', 'more-resource', 'more-tool', 'gdfkit')) {
    $t = ReadText (Join-Path $root "$repo\build\windows\Taskfile.yml")
    Check "$repo windows 构建默认 CGO=1" (($t -match 'CGO_ENABLED: .?\{\{\.CGO_ENABLED \| default "1"\}\}') -and ($t -notmatch 'CGO_ENABLED \| default "0"')) '模板默认 CGO=0，编出的 exe 打开 SQLCipher 必报 stub'
}
<# 脚手架模板同源，不修则生成的新仓一并中招 #>
foreach ($tpl in @('more\moreTemplate\goTmpl\wails3\basic\build\windows\Taskfile.yml', 'more\moreTemplate\goTmpl\wails3\base\build\windows\Taskfile.yml')) {
    $t = ReadText (Join-Path $root $tpl)
    Check "模板 $tpl 默认 CGO=1" (($t -match 'CGO_ENABLED: .?\{\{\.CGO_ENABLED \| default "1"\}\}') -and ($t -notmatch 'CGO_ENABLED \| default "0"')) '模板默认 CGO=0，新仓一并中招'
}

Write-Host "`n[1] 硬编码日期哨兵（2024-08-06 之外的新日期不得出现；署名 dt: 属注释元数据，豁免）" -ForegroundColor Cyan
foreach ($repo in @($repos) + $portalRepos + $productRepos) {
    if (-not (Test-Path -LiteralPath (Join-Path $root $repo))) { Check "$repo 仓库存在" $false '目录缺失'; continue }
    $hits = @()
    foreach ($f in Get-Sources $repo @('*.go', '*.ts', '*.tsx')) {
        $m = Select-String -LiteralPath $f.FullName -Pattern '20(25|26)-\d{2}-\d{2}' -Encoding UTF8 -ErrorAction SilentlyContinue
        <# 三类豁免都是有据可依的数据而非手写代码日期：
           1) 署名注释 dt:YYYY-MM-DD 记录作者改动时间；
           2) 种子 SQL 的 ctime/utime 固定时间戳（单引号包裹的完整时间字面量），随种子数据入库；
           3) 前端示例内容里的 date 字段，属演示数据。 #>
        $real = @($m | Where-Object {
            $l = $_.Line
            if ($l -match 'dt:\s*20\d{2}-\d{2}-\d{2}') { return $false }
            if ($l -match "'20\d{2}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}'") { return $false }
            if ($l -match "date:\s*'20\d{2}-\d{2}-\d{2}'") { return $false }
            return $true
        })
        if ($real.Count -gt 0) { $hits += ($f.FullName.Replace($root + '\', '') + ':' + $real[0].LineNumber) }
    }
    Check "$repo 无 2025/2026 硬编码日期" ($hits.Count -eq 0) ($hits -join ', ')
}

Write-Host "`n[1b] 注释口径（只准 /** … by:Leftyer dt:… */；// 与单星 /* */ 零容忍）" -ForegroundColor Cyan
<# 判定前先剥离字符串：https:// 与多行原始字符串里的提示词文本不是注释。
   Go 白名单：//go:、// indirect、/// <reference、// @、//nolint
   前端白名单：JSX 注释 {/* */}、块注释 /** */、/* eslint- 指令 #>
$commentGoOk = '^(//go:|// indirect|/// <reference|// @|//nolint)'
foreach ($repo in @($repos) + $portalRepos + $productRepos) {
    if (-not (Test-Path -LiteralPath (Join-Path $root $repo))) { continue }
    $goHits = @()
    $feHits = @()
    foreach ($f in Get-Sources $repo @('*.go')) {
        $raw = $false
        $n = 0
        foreach ($line in [System.IO.File]::ReadLines($f.FullName, [System.Text.UTF8Encoding]::new($false))) {
            $n++
            $tick = ([regex]::Matches($line, '`')).Count
            if ($raw) { if ($tick % 2 -eq 1) { $raw = $false }; continue }
            if ($tick % 2 -eq 1) { $raw = $true }
            $s = $line -replace '`[^`]*`', '``' -replace '"[^"]*"', '""' -replace "'[^']*'", "''"
            if ($s -match '(^|\s)//') {
                if ($s.Trim() -notmatch $commentGoOk) { $goHits += ($f.FullName.Replace($root + '\', '') + ':' + $n) }
            }
        }
    }
    foreach ($f in Get-Sources $repo @('*.ts', '*.tsx')) {
        if ($f.FullName -notmatch '\\frontend\\src\\') { continue }
        $n = 0
        foreach ($line in [System.IO.File]::ReadLines($f.FullName, [System.Text.UTF8Encoding]::new($false))) {
            $n++
            $s = $line -replace '`[^`]*`', '``' -replace '"[^"]*"', '""' -replace "'[^']*'", "''"
            if ($s -match '/\*(?!\*)') {
                $t = $line.Trim()
        <# eslint 指令是行内尾随写法（}, [deps]); /* eslint-disable-line */），按行内匹配 #>
                if ($t -notmatch '^\{/\*' -and $t -notmatch '^/\*\*' -and $line -notmatch '/\* eslint-') {
                    $feHits += ($f.FullName.Replace($root + '\', '') + ':' + $n)
                }
            }
        }
    }
    Check "$repo Go 注释只走块注释" ($goHits.Count -eq 0) (($goHits | Select-Object -First 3) -join ', ')
    Check "$repo 前端无单星 /* */" ($feHits.Count -eq 0) (($feHits | Select-Object -First 3) -join ', ')
}

Write-Host "`n[2] admin 口令与种子单一真源" -ForegroundColor Cyan
$kitSeed = Join-Path $root 'more-kit\pkg\morekit\morekit_seed.go'
$seedText = ReadText $kitSeed
Check 'kit 种子含 admin 摘要' ($seedText -match '\$2a\$10\$wpfBlj4xbSN6mtD/U8hHv\.8U2st5D/yPMNWG3sNWFS\.Fk5I\.BF8Ae') 'seedPwdAdmin 不是既定摘要'
Check 'kit 种子日期为 2024-08-06' ($seedText -match '2024-08-06 10:00:00') 'seedTime 被改'
$oldPwd = @()
foreach ($repo in $repos) {
    foreach ($f in Get-Sources $repo @('*.go', '*.md', '*.ts', '*.tsx')) {
        if (Select-String -LiteralPath $f.FullName -Pattern 'admin123' -Quiet -Encoding UTF8) { $oldPwd += $f.FullName.Replace($root + '\', '') }
    }
}
Check '全仓无 admin123 残留' ($oldPwd.Count -eq 0) ($oldPwd -join ', ')

Write-Host "`n[3] 审批默认关闭链路" -ForegroundColor Cyan
$boot = ReadText (Join-Path $root 'more-kit\pkg\morekit\morekit_bootstrap.go')
Check 'EnableApproval 默认 false' ($boot -match '(?m)^\s*EnableApproval bool\s*$') '开关默认值被改动'
Check '开关字典默认 0' ($seedText -match "'approval_enabled', '0'") '字典默认值不是 0'
Check 'kit 有 approvalBlocked 门禁' ((ReadText (Join-Path $root 'more-kit\pkg\morekit\morekit_service_biz_approval.go')) -match 'func approvalBlocked') '门禁函数缺失'
Check 'kit 无角色短路授权' ((ReadText (Join-Path $root 'more-kit\internal\kitauthz\kitauthz.go')) -match '(?s)if len\(roles\) == 0 \{[\s\S]*?return nil, nil') 'currentPermisItems 空角色未短路，RoleIdIn 会退化成全表授权'

Write-Host "`n[3b] 无前端工程的仓不得留 dist" -ForegroundColor Cyan
<# more-api 曾因批量脚本误建 frontend/dist 占位并提交，此闸防止再犯 by:Leftyer dt:2026-12-21 #>
foreach ($repo in @($repos) + $portalRepos + $productRepos) {
    $pkg = Join-Path $root "$repo\frontend\package.json"
    $dist = Join-Path $root "$repo\frontend\dist"
    if (-not (Test-Path -LiteralPath $pkg)) {
        Check "$repo 无前端工程则无 frontend/dist" (-not (Test-Path -LiteralPath $dist)) '无 package.json 却存在 frontend/dist 残留'
    }
}

Write-Host "`n[4] 依赖版本一致" -ForegroundColor Cyan
$kitVersions = @()
foreach ($repo in @('more-api', 'more-web', 'more-empty', 'more-daily')) {
    $gomod = ReadText (Join-Path $root "$repo\go.mod")
    $m = [regex]::Match($gomod, 'github\.com/Leftyer/more-kit v([0-9.]+)')
    $kitVersions += "$repo=$($m.Groups[1].Value)"
}
Check '四个宿主 more-kit 版本一致' (($kitVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($kitVersions -join ', ')
$httpVersions = @()
$shellVersions = @()
foreach ($repo in @('more-api', 'more-web', 'more-empty', 'more-daily')) {
    $gomod = ReadText (Join-Path $root "$repo\go.mod")
    $h = [regex]::Match($gomod, 'github\.com/Leftyer/more-kit/http v([0-9.]+)')
    $s = [regex]::Match($gomod, 'github\.com/Leftyer/more-kit/shell v([0-9.]+)')
    if ($h.Success) { $httpVersions += "$repo=$($h.Groups[1].Value)" }
    if ($s.Success) { $shellVersions += "$repo=$($s.Groups[1].Value)" }
    Check "$repo 子模块依赖唯一" (($h.Success -xor $s.Success)) '同一宿主混用 http 与 shell，或两者都缺'
}
Check 'http 子模块版本一致' (($httpVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($httpVersions -join ', ')
Check 'shell 子模块版本一致' (($shellVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($shellVersions -join ', ')
$uiSpecs = @()
foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
    $pkg = ReadText (Join-Path $root "$repo\frontend\package.json") | ConvertFrom-Json
    $uiSpecs += $pkg.dependencies.'@leftyer/ui'
    Check "$repo @leftyer/ui 声明为 latest" ($pkg.dependencies.'@leftyer/ui' -eq 'latest') "实际声明：$($pkg.dependencies.'@leftyer/ui')"
    $apiText = ReadText (Join-Path $root "$repo\frontend\src\utils\api.ts")
    Check "$repo 已注册 MoreTransport" ($apiText -match 'configureTransport\(\{') 'api.ts 未调用 configureTransport'
    $authText = ReadText (Join-Path $root "$repo\frontend\src\store\auth.ts")
    Check "$repo 认证走共享实现" ($authText -match 'createAuthStore' -and $authText -notmatch 'localforage') 'store/auth.ts 仍自带实现'
    $shims = @('components\Layout\HeaderLayout.tsx')
    foreach ($shim in $shims) {
        $shimText = ReadText (Join-Path $root "$repo\frontend\src\$shim")
        $ok = $shimText -match '@leftyer/ui' -and ($shimText.Length -lt 2400 -or $shimText -match 'BASE_VIEW_STYLE')
        Check "$repo $shim 走共享实现" $ok '该文件又长出本地实现'
    }
    foreach ($gone in @('components\TabBarPlugin.tsx', 'components\ActivityBarPlugin.tsx', 'components\Layout\KitViewLayout.tsx', 'components\UpgradeVersionPlugin.tsx', 'components\CaptchaPlugin.tsx')) {
        Check "$repo $gone 已下沉 more-ui" (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\$gone"))) '宿主又长出本地副本'
    }
    if ($repo -eq 'more-daily') { Check 'more-daily 类型集中于 utils/util.ts' (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\utils\dailyTypes.ts"))) 'dailyTypes.ts 又出现，类型分裂' }
    if ($repo -eq 'more-daily') { Check 'more-daily 无 adapters 聚合壳' (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\components\adapters.tsx"))) 'adapters.tsx 又出现' }
    foreach ($shell in @('components\ExportPlugin.tsx', 'components\UpPwdPlugin.tsx', 'components\UserInfoPlugin.tsx')) {
        Check "$repo $shell 无引用壳已删除" (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\$shell"))) '宿主又长出零引用壳'
    }
    $utilText = ReadText (Join-Path $root "$repo\frontend\src\utils\util.ts")
    $utilOk = $utilText -notmatch 'const CAPTCHA_POOL|export const captchaUtil =|export const exportUtility =|export const EXPORT_FORMAT_OPTIONS =|export const PLACEHOLDER ='
    Check "$repo utils/util.ts 展示层走共享实现" $utilOk 'utils/util.ts 又长出占位符/验证码/导出实现'
    $domainOk = $utilText -notmatch 'export const MENU_TAG =|export const ACT_CODE =|export const RES_TYPE_MAP|export const LEVEL_MAP|export const STATUS_MAP|export const APPROVAL_STATUS_MAP|export const DOC_STATUS =|export const ACT_CODE'
    Check "$repo utils/util.ts 领域映射走共享实现" $domainOk 'utils/util.ts 又长出菜单标签/动作码/状态映射'
    $tableOk = $utilText -notmatch 'export const indexColumn =|export const pagePagination =|export const confirmDelete =|export const dtoRows =|export const resData =|export interface TreeOption|export const buildTreeData ='
    Check "$repo utils/util.ts 表格工具走共享实现" $tableOk 'utils/util.ts 又长出分页/序号/确认框/树构建'
    $mainText = ReadText (Join-Path $root "$repo\frontend\src\main.tsx")
    Check "$repo main.tsx 先注册传输再初始化认证" ($mainText -match "import '\./utils/api';") 'main.tsx 缺少 api 副作用导入，刷新会退登录'
    $settingText = ReadText (Join-Path $root "$repo\frontend\src\pages\SettingView\SettingView.tsx")
    Check "$repo pages\SettingView\SettingView.tsx 走共享实现" ($settingText -match '@leftyer/ui' -and $settingText.Length -lt 9000) '该页面又长出本地实现'
    $mergedPages = @{ 'ApprovalView\ApprovalView.tsx' = @('ApprovalFlowView', 'ApprovalTaskView', 'ApprovalRecordView') }
    if ($repo -eq 'more-empty') { $mergedPages['BizView\BizView.tsx'] = @('DocView', 'LeaveView') }
    if ($repo -eq 'more-daily') { $mergedPages = @{ 'ApprovalView\ApprovalView.tsx' = @('ApprovalFlowView', 'ApprovalTaskView', 'ApprovalRecordView'); 'DailyView\DailyView.tsx' = @('DiaryView', 'ReviewView', 'TodoView', 'NotepadView'); 'CleanView\CleanView.tsx' = @('JunkView', 'LargeFileView') } }
    foreach ($page in $mergedPages.Keys) {
        $pagePath = Join-Path $root "$repo\frontend\src\pages\$page"
        $pageText = ReadText $pagePath
        $siblings = @(Get-ChildItem -LiteralPath (Split-Path $pagePath -Parent) -File -Filter *.tsx)
        $pageOk = $siblings.Count -eq 1 -and $pageText -notmatch 'createAuthStore|localforage'
        foreach ($name in $mergedPages[$page]) { $pageOk = $pageOk -and ($pageText -match "export function $name\b") }
        Check "$repo pages\$page 单文件多导出" $pageOk '目录又散成多文件或页面自带认证实现'
    }
    if ($repo -eq 'more-daily') {
        $pluginBad = @(Get-ChildItem -LiteralPath (Join-Path $root "$repo\frontend\src\components") -File -Filter *.tsx | Where-Object { $_.Name -ne 'appViewStyle.tsx' -and $_.Name -ne 'HeaderLayout.tsx' -and $_.Name -notlike '*Plugin.tsx' })
        Check 'more-daily components 除样式与布局外均带 Plugin 后缀' ($pluginBad.Count -eq 0) (($pluginBad | ForEach-Object { $_.Name }) -join ', ')
    }
}
Check '三端 @leftyer/ui 声明一致' (($uiSpecs | Sort-Object -Unique).Count -eq 1) ($uiSpecs -join ', ')
Check 'more-ui 传输接口存在' (Test-Path (Join-Path $root 'more-ui\src\transport.ts')) 'more-ui/src/transport.ts 缺失'
Check 'more-ui 视觉令牌存在' (Test-Path (Join-Path $root 'more-ui\src\tokens.ts')) 'more-ui/src/tokens.ts 缺失'

Write-Host "`n[4b] 下沉与依赖不变量" -ForegroundColor Cyan
foreach ($repo in @('more-empty', 'more-daily')) {
    $mgrPath = Join-Path $root "$repo\managers\manager.go"
    $mgr = ReadText $mgrPath
    $mgOk = $mgr -match 'moreshell\.' -and $mgr -notmatch 'GetScreen\(\)|dialog\.AddFilter|PromptForSingleSelection'
    Check "$repo 窗体逻辑走 moreshell" $mgOk 'manager.go 又内联了窗体或对话框逻辑'
    $flagHits = @()
    foreach ($f in Get-Sources $repo @('*.go')) {
        if (Select-String -LiteralPath $f.FullName -Pattern "dicval FROM sys_dict WHERE dickey = 'approval_enabled'" -Quiet -Encoding UTF8) { $flagHits += $f.FullName.Replace($root + '\', '') }
    }
    Check "$repo 审批开关读取收敛 morekit" ($flagHits.Count -eq 0) ($flagHits -join ', ')
}
$webTypeDir = Join-Path $root 'more-web\frontend\src\types'
$webCopies = @(Get-ChildItem $webTypeDir -File -ErrorAction SilentlyContinue | Where-Object { $_.Name -in @('kitrepository.ts', 'kitexport.ts') })
Check 'more-web 不再保留 kit 类型副本' ($webCopies.Count -eq 0) ("残留：" + (($webCopies | ForEach-Object { $_.Name }) -join ', '))
$webLocalRefs = @(Get-ChildItem (Join-Path $root 'more-web\frontend\src') -Recurse -Include *.ts, *.tsx -File | Where-Object { (ReadText $_.FullName) -match '@/types/(kitrepository|kitexport)' })
Check 'more-web 类型引用统一走 @leftyer/ui' ($webLocalRefs.Count -eq 0) ("残留：" + (($webLocalRefs | ForEach-Object { $_.Name }) -join ', '))
$authSrc = ReadText (Join-Path $root 'more-api\handlers\authGroup.go')
$authLines = @($authSrc -split "`r?`n")
$routeDecls = @()
$funcName = ''
for ($i = 0; $i -lt $authLines.Count; $i++) {
    $line = $authLines[$i]
    if ($line -match '^func\s+(\w+)\s*\(') { $funcName = $Matches[1]; continue }
    $ep = ''
    if ($line -match 'auth\.\w+\(`(/[A-Za-z0-9_\-:.]+)`') { $ep = $Matches[1] }
    elseif ($line -match 'managers\.Reg\w*\(auth,\s*`(/[A-Za-z0-9_\-:.]+)`') { $ep = $Matches[1] }
    if ($ep -eq '') { continue }
    $routeDecls += [pscustomobject]@{ Func = $funcName; Endpoint = $ep; Line = $line.Trim() }
}
$resDecl = @($routeDecls | Where-Object { $_.Func -eq 'resourceRoutes' })
$exemptMap = [ordered]@{ '/ExportFormats' = '仅元数据'; '/UpAvatar' = '自助写'; '/GetAvatar' = '展示型低敏读取' }
$ungated = @($resDecl | Where-Object { ($_.Line -notmatch 'actionGate\(') -and (-not $exemptMap.Contains($_.Endpoint)) })
Check '资源域端点全部声明动作门禁或显式豁免' (($resDecl.Count -ge 6) -and ($ungated.Count -eq 0)) ("端点 " + $resDecl.Count + " 条；未交代：" + (($ungated | ForEach-Object { $_.Endpoint }) -join ', '))
$gateExpect = [ordered]@{ '/uploadFile' = 'UPLOAD'; '/BatchFile' = 'DOWNLOAD'; '/Export' = 'DOWNLOAD' }
$gated = @($resDecl | Where-Object { $_.Line -match 'actionGate\(' })
$semantic = @()
foreach ($d in $gated) {
    if (-not $gateExpect.Contains($d.Endpoint)) { $semantic += ($d.Endpoint + '(挂门禁但未登记期望码)'); continue }
    $code = [regex]::Match($d.Line, 'actionGate\(`([A-Z]+)`\)').Groups[1].Value
    if ($code -ne $gateExpect[$d.Endpoint]) { $semantic += ($d.Endpoint + '(' + $code + '≠' + $gateExpect[$d.Endpoint] + ')') }
}
foreach ($k in $gateExpect.Keys) { if (@($gated | Where-Object { $_.Endpoint -eq $k }).Count -eq 0) { $semantic += ($k + '(已登记但未挂门禁)') } }
Check '资源域动作码与登记一致' ($semantic.Count -eq 0) ("错配：" + ($semantic -join ', '))
$staleExempt = @()
foreach ($k in $exemptMap.Keys) { if (@($resDecl | Where-Object { $_.Endpoint -eq $k }).Count -eq 0) { $staleExempt += $k } }
$both = @($resDecl | Where-Object { $exemptMap.Contains($_.Endpoint) -and ($_.Line -match 'actionGate\(') } | ForEach-Object { $_.Endpoint })
Check '豁免清单与资源域端点一致' (($staleExempt.Count -eq 0) -and ($both.Count -eq 0)) ("清单多余：" + ($staleExempt -join ', ') + "；豁免又挂门禁：" + ($both -join ', '))
$resKw = '(?i)(upload|download|export|import|avatar|file|template|attachment|blob|pack|zip|render|pdf|word|excel|media|video|audio|img)'
$stray = @($routeDecls | Where-Object { ($_.Func -ne 'resourceRoutes') -and ($_.Endpoint -match $resKw) })
Check '资源域语义端点不得写在 resourceRoutes 之外' ($stray.Count -eq 0) (($stray | ForEach-Object { $_.Func + ':' + $_.Endpoint }) -join ', ')
$knownFamily = '^/(Single|Get|Page|Count|Add|Update|Edit|Delete|BatchRemove|BatchAdd|Clear|Replace|Role|User|Bind|Submit|Approve|Withdraw|My|Biz|Save|Resolve|Check|Reset)'
$odd = @($routeDecls | Where-Object { ($_.Func -ne 'resourceRoutes') -and ($_.Endpoint -notmatch $knownFamily) })
Check 'resourceRoutes 之外端点均属已登记命名族' ($odd.Count -eq 0) (($odd | ForEach-Object { $_.Func + ':' + $_.Endpoint }) -join ', ')
$authBody = [regex]::Match($authSrc, '(?s)func AuthRouter\(apiGroup \*gin\.RouterGroup\) \{.*?\n\}').Value
Check 'resourceRoutes 已在 AuthRouter 注册' (($authBody -ne '') -and ($authBody -match '(?m)^\s*resourceRoutes\(auth\)')) 'AuthRouter 未调用 resourceRoutes 或函数体识别失败'
$upHandler = [regex]::Match((ReadText (Join-Path $root 'more-api\managers\manager.go')), '(?s)func HandleUploadFile\(.*?\n\}')
Check '上传 handler 不重复动作判定' (-not $upHandler.Value.Contains('RequireActionCode')) 'handler 与路由层双写，移除 handler 内的 RequireActionCode'
Check '导出服务注释声明菜单域边界' ((ReadText (Join-Path $root 'more-kit\pkg\morekit\morekit_export.go')) -match '按菜单域收敛') 'ExportService 注释缺失，改为服务端取数时无提示收敛'
$emptyReadme = ReadText (Join-Path $root 'more-empty\README.md')
Check 'more-empty README 含示例业务删除清单' ($emptyReadme -match '示例业务与删除清单') '示例业务清单缺失，模板使用者不知道要删什么'
$selfText = ReadText $PSCommandPath
Check '门禁脚本读取统一走 ReadText' ($selfText -notmatch 'Get-Content\s+-LiteralPath[^\r\n]*-Raw') '又退回裸 Get-Content，PS 5.1 下中文会误读'
Check 'more-api .gitignore 忽略 bin' ((ReadText (Join-Path $root 'more-api\.gitignore')) -match '(?m)^bin/?\r?$') '缺少 bin/'
$uiPkg = ReadText (Join-Path $root 'more-ui\package.json') | ConvertFrom-Json
Check 'more-ui 声明 node >=22' ($uiPkg.engines.node -eq '>=22') "实际声明：$($uiPkg.engines.node)"

Write-Host "`n[4c] 十一库薄壳契约（登记 / 入口 / 依赖 / 下沉）" -ForegroundColor Cyan
$uiVersion = $uiPkg.version
<# 共享层消费者名单从磁盘推导：凡 frontend/package.json 声明 @leftyer/ui 的仓库即纳入。
   0.8.20 / 0.8.28 / 0.8.30 三次「三宿主 lock 落后」的根因是手写名单只覆盖 $portalRepos，
   两套名单并存必漏，故改为推导，今后新增仓库自动纳入，不必再手工补名单 by:Leftyer dt:2026-12-15 #>
$uiConsumers = @(
    Get-ChildItem -LiteralPath $root -Directory | Sort-Object Name | ForEach-Object {
        $pjProbePath = Join-Path $_.FullName 'frontend\package.json'
        if (Test-Path -LiteralPath $pjProbePath) {
            $depsProp = (ReadText $pjProbePath | ConvertFrom-Json).PSObject.Properties['dependencies']
            if ($depsProp -and $depsProp.Value -and ($depsProp.Value.PSObject.Properties.Name -contains '@leftyer/ui')) { $_.Name }
        }
    }
)
Write-Host "      共享层消费者 $($uiConsumers.Count) 仓：$($uiConsumers -join ', ')" -ForegroundColor DarkGray
foreach ($repo in $uiConsumers) {
    $pjUi = ReadText (Join-Path $root "$repo\frontend\package.json") | ConvertFrom-Json
    Check "$repo @leftyer/ui 声明为 latest" ($pjUi.dependencies.'@leftyer/ui' -eq 'latest') "实际：$($pjUi.dependencies.'@leftyer/ui')"
    $lockPathUi = Join-Path $root "$repo\frontend\package-lock.json"
    $lockVerUi = if (Test-Path -LiteralPath $lockPathUi) { [regex]::Match((ReadText $lockPathUi), 'ui-([0-9.]+)\.tgz').Groups[1].Value } else { 'NOLOCK' }
    Check "$repo lock 的 @leftyer/ui 与 more-ui 同版" ($lockVerUi -eq $uiVersion) "lock=$lockVerUi more-ui=$uiVersion"
}
foreach ($repo in $portalRepos) {
    $kn = Join-Path $root "$repo\knowledge.json"
    if (-not (Test-Path -LiteralPath $kn)) { Check "$repo knowledge.json 存在" $false '缺 knowledge.json，门户注册表取不到该库'; continue }
    $kv = ReadText $kn | ConvertFrom-Json
    $kvKeys = @('name', 'title', 'uniqueId', 'routePrefix', 'dbFile', 'devPort', 'go', 'portal', 'order')
    $kvMiss = @($kvKeys | Where-Object { -not ($kv.PSObject.Properties.Name -contains $_) })
    Check "$repo knowledge.json 字段齐全" ($kvMiss.Count -eq 0) ("缺项：" + ($kvMiss -join ', '))
    Check "$repo uniqueId 前缀 leftyer." ([string]$kv.uniqueId -match '^leftyer\.') "实际：$($kv.uniqueId)"
    <# 门户是应用而非可被引用的 Go module，其 go.mod module 名即应用名 more；knowledge.json.go 记录的是仓库地址，故只对子库校验 #>
    if ($kv.portal -ne $true) {
        $mod = [regex]::Match((ReadText (Join-Path $root "$repo\go.mod")), '(?m)^module\s+(\S+)').Groups[1].Value
        Check "$repo go module 与登记一致" ($mod -ceq [string]$kv.go) "module=$mod 登记=$($kv.go)"
    }
    Check "$repo main.go 走 moreshell.Run" ((ReadText (Join-Path $root "$repo\main.go")) -match 'moreshell\.Run') '入口未统一到 moreshell'
    $pj = ReadText (Join-Path $root "$repo\frontend\package.json") | ConvertFrom-Json
    <# swc 1.16.x 起改为「先materialize原生绑定到用户安全缓存目录」再加载，本机进程 SID 与缓存目录所有者不一致，
       三个默认候选目录与 SWC_NATIVE_BINDING_CACHE 自定义目录全部被判 valid=false（cache directory belongs to another user），
       1.15.47 把 .node 直接放在包内、无缓存步骤，故锁定于此。升级前须先解决目录所有权，否则 11 个 plugin-react-swc 仓全部构建失败
       by:Leftyer dt:2026-12-15 #>
    Check "$repo @swc/core 固定 1.15.47" ($pj.devDependencies.'@swc/core' -eq '1.15.47') "实际：$($pj.devDependencies.'@swc/core')"
}
foreach ($repo in $libRepos) {
    foreach ($gone in @('components\ExportPlugin.tsx', 'components\TabWidgetsPlugin.tsx')) {
        Check "$repo $gone 已下沉 more-ui" (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\$gone"))) '子库又长出本地副本'
    }
    $homePath = Join-Path $root "$repo\frontend\src\pages\Home.tsx"
    $homeText = if (Test-Path -LiteralPath $homePath) { ReadText $homePath } else { '' }
    $homeOk = ($homeText -match 'TabLabel') -and ($homeText -notmatch 'components/TabWidgetsPlugin')
    Check "$repo Home.tsx 页签件取 @leftyer/ui" $homeOk '页签标签仍引用本地实现'
    $authPath = Join-Path $root "$repo\frontend\src\store\auth.ts"
    Check "$repo 认证走共享实现" ((Test-Path -LiteralPath $authPath) -and ((ReadText $authPath) -match 'createAuthStore')) 'store/auth.ts 缺失或仍自带实现'
    <# 七页注册表固定落在 pages/SettingView/index.tsx：页面实现全部来自 @leftyer/ui，本地只做 props 接线，行数上限 40 #>
    $settingPath = Join-Path $root "$repo\frontend\src\pages\SettingView\index.tsx"
    $settingText = if (Test-Path -LiteralPath $settingPath) { ReadText $settingPath } else { '' }
    $settingLines = if ($settingText) { @($settingText -split "`r?`n").Count } else { 999 }
    Check "$repo 七页注册表仅注入位" ($settingText -match '@leftyer/ui' -and $settingLines -le 40) "行数 $settingLines 或未引用共享实现"
    $apiPath = Join-Path $root "$repo\frontend\src\utils\api.ts"
    Check "$repo utils/api.ts 为唯一后端出口" ((Test-Path -LiteralPath $apiPath) -and ((ReadText $apiPath) -match 'configureTransport\(')) '缺 configureTransport 注册'
    <# 壳内顶栏、布局、个人信息、改密、升级、组织上下文六件已全部下沉 more-ui，本地副本复活即视为回归 #>
    foreach ($gone in @('components\UserInfoPlugin.tsx', 'components\UpPwdPlugin.tsx', 'components\UpgradeVersionPlugin.tsx', 'components\Layout\HeaderLayout.tsx', 'components\Layout\KitViewLayout.tsx', 'components\AppStatus\AppState.tsx')) {
        Check "$repo $gone 已下沉 more-ui" (-not (Test-Path -LiteralPath (Join-Path $root "$repo\frontend\src\$gone"))) '壳内又长出本地副本'
    }
    <# 顶栏改为受控件：版本号走数据字典键，窗口尺寸由壳显式下发，恢复初始化在子库不出现 #>
    $shellOk = ($homeText -match 'KitShellLayout') -and ($homeText -match '<HeaderLayout user=\{headerUser\}') -and ($homeText -match 'versionDictKey') -and ($homeText -match 'windowSize')
    Check "$repo Home.tsx 布局与顶栏取 @leftyer/ui" $shellOk '仍引用本地布局组件或未按受控契约传参'
    $appText = ReadText (Join-Path $root "$repo\frontend\src\App.tsx")
    Check "$repo 组织上下文取 @leftyer/ui" ($appText -match "from '@leftyer/ui'" -and $appText -match 'CurrentOrgProvider' -and $appText -notmatch 'AppState') '组织上下文仍落在壳内'
    $apiText = ReadText $apiPath
    Check "$repo 传输层覆盖顶栏依赖" ($apiText -match 'getDictList' -and $apiText -match 'setWindowSize') '缺 getDictList / setWindowSize 注册'
    <# 页面级样式已在 more-ui 的 ViewStyle 收口，十库本地文件只允许「展开 + 域内自有键」。
       142 个共有键一旦在本地重新出现，就是第五份副本；行数上限用于兜住继续追加共有样式的写法。 #>
    $stylePath = Join-Path $root "$repo\frontend\src\components\appViewStyle.tsx"
    $styleText = if (Test-Path -LiteralPath $stylePath) { ReadText $stylePath } else { '' }
    $styleLines = if ($styleText) { @($styleText -split "`r?`n").Count } else { 999 }
    $revived = @()
    foreach ($k in @('loginPage', 'homePage', 'header', 'page', 'toolbar', 'tableCard', 'navIcon', 'tooltipRight', 'settingMenu', 'configRoot', 'roleCard', 'exportCard')) {
        if ($styleText -match "(?m)^\s{4}$($k):") { $revived += $k }
    }
    $styleOk = ($styleText -match 'ViewStyle as kitViewStyle') -and ($styleText -match '\.\.\.kitViewStyle') -and ($revived.Count -eq 0) -and ($styleLines -le 230)
    Check "$repo 共有样式复用 more-ui" $styleOk "展开缺=$(-not ($styleText -match '\.\.\.kitViewStyle')) 复活键=$($revived -join ',') 行数=$styleLines"
    <# 设置页落点：侧栏数据上提到 Home 后，点「设置」直接渲染首个设置项，空态只留给「后端没有设置项」。 #>
    Check "$repo 设置页默认落首项" ($homeText -match 'useSettingItems' -and $homeText -match 'items=\{settingItems\}') '设置页又回到空态兜底，用户点设置只看得到空白'
    <# 注册表键与 kit 种子的七页 tag 同名，键名一漂移整片设置页就是「页面不存在」。 #>
    $missingViews = @('UserInfoView', 'RoleInfoView', 'OrgInfoView', 'MenuInfoView', 'ActionInfoView', 'DictInfoView', 'LogInfoView' | Where-Object { $settingText -notmatch $_ })
    Check "$repo 设置注册表键对齐种子" ($missingViews.Count -eq 0) "缺键：$($missingViews -join ',')"
}
<# 域库装配：每个域库的 Bootstrap 都会把 kit 全局库句柄改成自己，装完必须还给主库，
   否则页头产品名读工具库字典、首页九宫格读工具分类。 #>
$portalRepo = ReadText (Join-Path $root 'more\repositories\repository.go')
Check 'more 域库装配后归还主库' ($portalRepo -match 'initDomainConfigs\(\)' -and $portalRepo -match 'morekit\.SetDBManager\(domains\.DBManager\)') '缺 SetDBManager(domains.DBManager)，页头产品名会被最后一个域库顶掉'
<# 旧版设置导航：InitData 只跑一次，旧库必须每次启动清掉 tag=moreUser 系七条，否则左侧导航新旧两套并存。 #>
$portalInit = ReadText (Join-Path $root 'more\repositories\repository_InitDB.go')
Check 'more 旧版设置导航启动期清理' ($portalInit -match 'func PruneLegacySettingNav\(' -and $portalRepo -match 'PruneLegacySettingNav\(context\.Background\(\), domains\.DBManager\)') '旧库左侧设置导航会重复成十四项'
$git = (Get-Command git -ErrorAction SilentlyContinue).Source
if (-not $git -and (Test-Path 'C:\Program Files\Git\cmd\git.exe')) { $git = 'C:\Program Files\Git\cmd\git.exe' }
$webMod = ReadText (Join-Path $root 'more-web\go.mod')
$apiVer = [regex]::Match($webMod, 'github\.com/Leftyer/more-api v([0-9.]+)').Groups[1].Value
if ($git) {
    $apiTags = & $git -C (Join-Path $root 'more-api') tag --list "v$apiVer"
    Check 'more-web 钉的 more-api 版本有对应 tag' ([bool]$apiTags) "more-api 缺 tag v$apiVer"
} else {
    Check 'more-web 钉的 more-api 版本有对应 tag' $true 'git 不可用，跳过校验'
}
foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
    if ((ReadText (Join-Path $root "$repo\.workflow\ci.yml")) -notmatch 'npm ci') { continue }
    $lockTracked = if ($git) { [bool](& $git -C (Join-Path $root $repo) ls-files 'frontend/package-lock.json') } else { $true }
    Check "$repo 用 npm ci 且 lock 已入库" $lockTracked 'CI 用 npm ci 但 package-lock.json 未跟踪，流水线必然失败'
}
foreach ($repo in @('more-kit', 'more-api', 'more-web', 'more-empty', 'more-daily', 'more-ui')) {
    $readme = Join-Path $root "$repo\README.md"
    $rOk = (Test-Path -LiteralPath $readme) -and ((ReadText $readme) -match '发布顺序')
    Check "$repo README 写明发布顺序" $rOk '缺少发布顺序段'
}

Write-Host "`n[4d] 注册表真源对账（knowledge.json ↔ modules.go ↔ 门户页面）" -ForegroundColor Cyan
<# 11 份 knowledge.json 是路由契约的源，more/domains/modules.go 是它的生成物，门户 pages 目录是真实页面。
   三者此前无任何交叉校验：knowledge.json 改了不重跑生成器，modules.go 会静默陈旧；routePrefix 写错，
   门户里就是一条点进去 404 的菜单。此处按页签规则 toPath(pageKey) 反推可达路径集合做对账。 #>
$pagesDir = Join-Path $root 'more\frontend\src\pages'
$pageKeys = @()
if (Test-Path -LiteralPath $pagesDir) {
    $pageKeys += @(Get-ChildItem $pagesDir -Directory | ForEach-Object { $_.Name })
    $pageKeys += @(Get-ChildItem $pagesDir -File -Filter *.tsx | ForEach-Object { [System.IO.Path]::GetFileNameWithoutExtension($_.Name) })
}
$routeSet = @($pageKeys | ForEach-Object { '/' + ($_ -replace 'View$', '').ToLower() })
Check '门户 pages 目录可枚举' ($pageKeys.Count -gt 0) "pages 目录为空或缺失：$pagesDir"
$routerText = ReadText (Join-Path $root 'more\frontend\src\router\index.tsx')
Check '门户 toPath 页签规则未变' ($routerText -match "replace\(/View\$/,\s*''\)\.toLowerCase\(\)") 'toPath 规则改动后本段对账需同步'

<# modules.go 由 tools/genmodules.go 生成，正则只认生成器产出的单行字面量形态，形态变了即视为生成器被手改 #>
$regText = ReadText (Join-Path $root 'more\domains\modules.go')
$regPat = '\{Name: `([^`]*)`, Title: `([^`]*)`, UniqueId: `([^`]*)`, RoutePrefix: `([^`]*)`, DbFile: `([^`]*)`, DevPort: (\d+), Npm: `([^`]*)`, Go: `([^`]*)`, Portal: (true|false), Order: (\d+)\}'
$regRows = @{}
foreach ($m in [regex]::Matches($regText, $regPat)) {
    $regRows[$m.Groups[3].Value] = @{
        name = $m.Groups[1].Value; title = $m.Groups[2].Value; routePrefix = $m.Groups[4].Value
        dbFile = $m.Groups[5].Value; devPort = $m.Groups[6].Value; npm = $m.Groups[7].Value
        go = $m.Groups[8].Value; portal = $m.Groups[9].Value; order = $m.Groups[10].Value
    }
}
Check 'modules.go 模块条数与十一库一致' ($regRows.Count -eq $portalRepos.Count) "注册表 $($regRows.Count) 条，仓库 $($portalRepos.Count) 个，改 knowledge.json 后请重跑 tools/genmodules.go"

foreach ($repo in $portalRepos) {
    $kv = ReadText (Join-Path $root "$repo\knowledge.json") | ConvertFrom-Json
    $rp = [string]$kv.routePrefix
    Check "$repo routePrefix 命中门户真实页面" ($routeSet -contains $rp) "routePrefix=$rp，页面可达集合：$($routeSet -join ',')"
    $row = $regRows[[string]$kv.uniqueId]
    if (-not $row) { Check "$repo 已进 modules.go 注册表" $false "uniqueId=$($kv.uniqueId) 未出现在生成物中"; continue }
    $diff = @()
    foreach ($f in @('routePrefix', 'dbFile', 'go', 'order')) {
        $want = [string]$kv.$f
        if ($f -eq 'go' -and $kv.portal -eq $true) { continue }
        if ($row[$f] -cne $want) { $diff += "$f 生成物=$($row[$f]) 源=$want" }
    }
    if ([string]$kv.devPort -cne $row.devPort) { $diff += "devPort 生成物=$($row.devPort) 源=$($kv.devPort)" }
    Check "$repo modules.go 与 knowledge.json 同源" ($diff.Count -eq 0) ($diff -join '; ')
}

<# 门户壳层同源：布局与页面级样式必须来自 @leftyer/ui，本地只允许保留门户业务页自有键。
   本地 KitViewLayout/HeaderLayout 副本一旦重建，就是又一份壳层分叉，页面改版要改十七处。 #>
$portalSrc = Join-Path $root 'more\frontend\src'
$portalStylePath = Join-Path $portalSrc 'components\appViewStyle.tsx'
$portalStyleText = ReadText $portalStylePath
$portalStyleLines = if ($portalStyleText) { @($portalStyleText -split "`r?`n").Count } else { 9999 }
Check '门户页面样式展开 more-ui ViewStyle' ($portalStyleText -match 'ViewStyle as kitViewStyle' -and $portalStyleText -match '\.\.\.kitViewStyle') '门户 appViewStyle 未展开共享 ViewStyle，共有键会各自漂移'
Check '门户页面样式文件行数收敛' ($portalStyleLines -le 600) "门户 appViewStyle 行数=$portalStyleLines，超过 600 说明又长出共有键"
Check '门户无本地 KitViewLayout 副本' (-not (Test-Path -LiteralPath (Join-Path $portalSrc 'components\Layout\KitViewLayout.tsx'))) 'components/Layout/KitViewLayout.tsx 已下沉到 @leftyer/ui 的 KitShellLayout，勿重建'
$portalLayoutHits = @(Get-ChildItem -Path (Join-Path $portalSrc 'pages') -Recurse -Include *.tsx | Where-Object { [System.IO.File]::ReadAllText($_.FullName) -match "components/Layout/KitViewLayout" })
Check '门户页面不引用本地布局' ($portalLayoutHits.Count -eq 0) "仍有 $($portalLayoutHits.Count) 个页面引用 components/Layout/KitViewLayout"

<# 顶栏与个人中心三件同源：门户只允许保留一个薄适配层转发用户态，布局本体与弹窗实现都在 @leftyer/ui。
   适配层一旦长回业务逻辑，就是第十七份副本，用户态与窗口控制会重新分叉。 #>
$portalHeaderPath = Join-Path $portalSrc 'components\Layout\HeaderLayout.tsx'
$portalHeaderText = ReadText $portalHeaderPath
$portalHeaderLines = if ($portalHeaderText) { @($portalHeaderText -split "`r?`n").Count } else { 9999 }
Check '门户顶栏为共享层适配层' ($portalHeaderText -match 'HeaderLayout as KitHeaderLayout' -and $portalHeaderLines -le 45) "行数=$portalHeaderLines，未复用 @leftyer/ui 的 HeaderLayout"
$portalCopies = @('components\UserInfoPlugin.tsx', 'components\UpPwdPlugin.tsx', 'components\UpgradeVersionPlugin.tsx', 'components\AppStatus\AppStCurrentOrg.tsx')
$rebuilt = @($portalCopies | Where-Object { Test-Path -LiteralPath (Join-Path $portalSrc $_) })
Check '门户不重建个人中心与组织上下文副本' ($rebuilt.Count -eq 0) "已下沉到 @leftyer/ui，勿重建：$($rebuilt -join ', ')"
Check '门户注册共享传输实现' ((ReadText (Join-Path $portalSrc 'App.tsx')) -match 'configureTransport\(') 'App.tsx 未调用 configureTransport，共享视图取不到后端'

<# 门户启动三处硬伤都只在「换台机器实跑」时暴露：设备指纹没赋值、种子 SQL 拼出双括号、设置页停在空态。
   离线静态断言兜住它们，避免再出现「本机能跑、新机器起不来」。 #>
$moreInit = ReadText (Join-Path $root 'more\repositories\repository.go')
Check '门户设备指纹取自 kit' ($moreInit -match 'domains\.DeviceId = morekit\.DeviceGetId\(\)') 'DeviceId 未赋值，InitConfig 会直接报「获取设备ID失败」并退出'
<# more-stocker 与门户同一套 InitConfig 写法，判空在先；漏赋值时构建照样过，双击即 FATAL by:Leftyer dt:2026-12-25 #>
Check 'more-stocker 设备指纹取自 kit' ((ReadText (Join-Path $root 'more-stocker\repositories\repository.go')) -match 'domains\.DeviceId = morekit\.DeviceGetId\(\)') 'more-stocker 的 InitConfig 判空在先，不赋值直接「获取设备ID失败」'
$moreInitDB = ReadText (Join-Path $root 'more\repositories\repository_InitDB.go')
Check '门户种子 SQL 前缀不多左括号' ($moreInitDB -match 'parentid\) VALUES \x60') 'categoryInsert 末尾带左括号，与调用方拼出双括号，SQLite 报 near "ON"'
Check '门户设置页默认落首项' ((ReadText (Join-Path $root 'more\frontend\src\pages\MoreSettingView\MoreSettingView.tsx')) -match 'openSettingTab\(sideItems\[0\]\)') '门户进入设置不再自动打开首个设置项'

<# 注册表运行期接线：离线对账只能防「改了源忘记重跑生成器」，管不到「注册表登记了但门户取不到」。
   domains.Modules 必须被 Go 侧真实消费并经 ListModules 暴露，门户启动时比对其与真实页面集合，
   这条链路是阶段 2 注册表真源目标的运行期一半，缺任何一段都只是一份静态清单。 #>
$portalGoFiles = @(Get-ChildItem -Path (Join-Path $root 'more') -Recurse -Filter *.go | Where-Object { $_.Name -ne 'modules.go' -and $_.FullName -notmatch '\\node_modules\\|\\moreTemplate\\' })
$registryConsumers = @($portalGoFiles | Where-Object { [System.IO.File]::ReadAllText($_.FullName) -match 'domains\.Modules' })
Check '注册表被 Go 侧真实消费' ($registryConsumers.Count -gt 0) 'domains.Modules 在门户 Go 侧零消费，注册表仍只是静态数据'
Check 'ListModules 服务已定义' ((ReadText (Join-Path $root 'more\managers\manager.go')) -match 'func \(s \*DefaultService\) ListModules\(') 'manager.go 缺 ListModules，门户取不到模块级元数据'
Check '门户启动校验注册表' ((ReadText (Join-Path $portalSrc 'App.tsx')) -match 'ListModules\(\)') 'App.tsx 未消费 ListModules，模块级元数据没有运行期校验'
Check '路由元数组可被外部复用' ((ReadText (Join-Path $portalSrc 'router\index.tsx')) -match 'export const routeMetaList') 'routeMetaList 未导出，注册表校验无法比对页面路径'
$null = Ensure-Bindings 'more'
$portalBinding = Join-Path $portalSrc '..\bindings\github.com\Leftyer\more\managers\defaultservice.ts'
$portalBindingText = if (Test-Path -LiteralPath $portalBinding) { ReadText $portalBinding } else { '' }
Check '注册表绑定已生成' ($portalBindingText -match 'export function ListModules\(') 'bindings 缺 ListModules，先跑 wails3 generate bindings -clean -ts'

Write-Host "`n[4e] 页签状态同源（globalState ↔ 门户页面）" -ForegroundColor Cyan
<# 页签状态同源：门户曾私藏一份 globalTabs，与 @leftyer/ui 的 globalState 各养一套，关tab语义会分叉。
   现在只允许共享层持有 Provider，门户全部页面经 @leftyer/ui 取 useGlobalTab。 #>
Check '门户无本地页签实现' (-not (Test-Path -LiteralPath (Join-Path $portalSrc 'store\globalTabs.tsx'))) 'store/globalTabs.tsx 已下沉到 @leftyer/ui 的 globalState，勿重建'
$tabScanDirs = @('pages', 'hooks', 'components', 'store') | ForEach-Object { Join-Path $portalSrc $_ } | Where-Object { Test-Path -LiteralPath $_ }
$tabHits = @(Get-ChildItem -Path $tabScanDirs -Recurse -Include *.ts, *.tsx | Where-Object { [System.IO.File]::ReadAllText($_.FullName) -match 'globalTabs' })
Check '门户页面不引用本地页签' ($tabHits.Count -eq 0) "仍有 $($tabHits.Count) 个文件引用 globalTabs：$(($tabHits | ForEach-Object { $_.Name }) -join ', ')"
$kitTabsText = ReadText (Join-Path $root 'more-ui\src\store\globalState.tsx')
Check '共享层页签齐三方法' ($kitTabsText -match 'closeOtherTabs' -and $kitTabsText -match 'resetTabs' -and $kitTabsText -match 'newBlankTab') 'globalState 缺门户用到的关闭其他/重置/新建空白'
Check '门户页签 Provider 来自共享层' ((ReadText (Join-Path $portalSrc 'App.tsx')) -match "import \{[^}]*GlobalTabProvider[^}]*\} from '@leftyer/ui'") 'App.tsx 未从 @leftyer/ui 引入 GlobalTabProvider'
Check '页签项契约单一定义' (([regex]::Matches((ReadText (Join-Path $root 'more-ui\src\util.ts')), 'export interface GlobalTabItem')).Count -eq 1) 'GlobalTabItem 在共享层重复声明'

Write-Host "`n[4f] 领域包消费（门户 ↔ 10 领域包）" -ForegroundColor Cyan
<# 领域包消费：门户曾把 10 个模块的实现整份私藏在 pages 下，与领域包各养一套。
   现在模块页只装配顶栏，实现由 @leftyer/more-<d> 提供，页面目录只允许剩一个装配文件。 #>
$domainViews = [ordered]@{
    MoreToolView = 'more-tool'; MoreBookView = 'more-book'; MoreCodeView = 'more-coder'
    MoreLanguageView = 'more-language'; MoreProjectView = 'more-project'; MoreEducationView = 'more-education'
    MoreConfucianismView = 'more-confucianism'; MoreBusinessView = 'more-business'
    MoreArtintView = 'more-artint'; MoreResourceView = 'more-resource'
}
$portalPkgText = ReadText (Join-Path $portalSrc '..\package.json')
$missingPkg = @($domainViews.Values | Where-Object { $portalPkgText -notmatch [regex]::Escape("@leftyer/$_") })
Check '门户声明 10 个领域包' ($missingPkg.Count -eq 0) "未声明：$($missingPkg -join ', ')"
<# 领域包已以 npm 公共包形态发布，门户必须按 latest 消费；退回 file: 会让门户悄悄用回本地源码，
   使「发布版可用」这件事失去验证意义 by:Leftyer dt:2026-12-15 #>
$pkgFileDeps = @($domainViews.Values | Where-Object { $portalPkgText -match ('"@leftyer/' + [regex]::Escape($_) + '"\s*:\s*"file:') })
Check '门户领域包不挂本地链接' ($pkgFileDeps.Count -eq 0) "仍为 file: 链接：$($pkgFileDeps -join ', ')"
$pkgNotLatest = @($domainViews.Values | Where-Object { $portalPkgText -notmatch ('"@leftyer/' + [regex]::Escape($_) + '"\s*:\s*"latest"') })
Check '门户领域包声明 latest' ($pkgNotLatest.Count -eq 0) "未写 latest：$($pkgNotLatest -join ', ')"
foreach ($view in $domainViews.Keys) {
    $dir = Join-Path $portalSrc "pages\$view"
    $files = @(Get-ChildItem -LiteralPath $dir -Recurse -File -ErrorAction SilentlyContinue)
    Check "$view 仅剩装配文件" ($files.Count -eq 1) "目录仍有 $($files.Count) 个文件，领域实现未下沉"
    $viewFile = Join-Path $dir "$view.tsx"
    $viewText = if (Test-Path -LiteralPath $viewFile) { [System.IO.File]::ReadAllText($viewFile) } else { '' }
    Check "$view 消费领域包" ($viewText -match [regex]::Escape("@leftyer/$($domainViews[$view])")) "$view.tsx 未引用 @leftyer/$($domainViews[$view])"
    Check "$view 注入宿主顶栏" ($viewText -match 'header=\{\s*<HeaderLayout') "$view.tsx 未把门户 HeaderLayout 注入为 header"
}
$wsMissing = @()
foreach ($d in $domainViews.Values) {
    $idxFile = Join-Path $root "$d\frontend\packages\$d\src\index.ts"
    $idxText = if (Test-Path -LiteralPath $idxFile) { [System.IO.File]::ReadAllText($idxFile) } else { '' }
    if ($idxText -notmatch "from '\./Workspace\.js'") { $wsMissing += $d }
}
Check '10 包均导出 Workspace 入口' ($wsMissing.Count -eq 0) "缺 Workspace 导出：$($wsMissing -join ', ')"
<# 模块导航静态化后，领域包不再读 sys_category，种子里的模块子项若与包内 tag 不符即为脏数据。
   book 的种子曾是废弃页面的残留（有声听书/词典翻译/格式转换/书单推荐/导入导出/设置），
   这里做双向对账：种子 tag 必须能在包内找到，废弃页面 tag 不得复活 by:Leftyer dt:2026-12-15 #>
$bookSeedText = ReadText (Join-Path $root 'more\repositories\repository_InitDB.go')
$bookSeedStart = $bookSeedText.IndexOf('func InitDBDataSysCategoryMoreBook(')
$bookSeedNext = $bookSeedText.IndexOf("`nfunc ", $bookSeedStart + 10)
$bookSeedSeg = if ($bookSeedNext -gt 0) { $bookSeedText.Substring($bookSeedStart, $bookSeedNext - $bookSeedStart) } else { $bookSeedText.Substring($bookSeedStart) }
$bookSeedTags = @([regex]::Matches($bookSeedSeg, '"(moreBook[A-Za-z0-9]+)",\s*\d+\}') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique)
$bookPkgText = ''
Get-ChildItem (Join-Path $root 'more-book\frontend\packages\more-book\src') -Recurse -Include *.ts, *.tsx -File | ForEach-Object { $bookPkgText += [System.IO.File]::ReadAllText($_.FullName) + "`n" }
$bookSeedDead = @($bookSeedTags | Where-Object { $bookPkgText -notmatch ('\b' + [regex]::Escape($_) + '\b') })
Check 'book 种子 tag 均在包内有实现' ($bookSeedTags.Count -gt 0 -and $bookSeedDead.Count -eq 0) "种子 $($bookSeedTags.Count) 条，无实现：$($bookSeedDead -join ', ')"
$bookRetired = @('moreBookAudiobook', 'moreBookDict', 'moreBookConvert', 'moreBookBooklist', 'moreBookTransfer', 'moreBookSetting')
$bookRevived = @($bookRetired | Where-Object { $bookSeedText -match ('"' + [regex]::Escape($_) + '"') })
Check 'book 六个废弃页面 tag 未复活' ($bookRevived.Count -eq 0) "种子又写入：$($bookRevived -join ', ')"
Check 'useModuleNav 死代码未复活' (-not (Test-Path -LiteralPath (Join-Path $portalSrc 'hooks\useModuleNav.tsx'))) 'hooks/useModuleNav.tsx 零消费者，已删除，勿重建'

<# 菜单授权必须一次取齐：loadNavPermis 内唯一一次 getCurrentPermis 调用，
   由 initAuth 与 Login 成功后共用；禁用「每个模块页各挂一次请求」的旧写法。 #>
$portalAuthText = ReadText (Join-Path $portalSrc 'store\auth.ts')
$permisCallCount = ([regex]::Matches($portalAuthText, 'getCurrentPermis\(')).Count
Check '门户菜单授权单次请求' ($permisCallCount -eq 1) "store/auth.ts 中 getCurrentPermis( 出现 $permisCallCount 次，应只在 loadNavPermis 内 1 次"
Check '门户菜单授权由 store 下发' ($portalAuthText -match 'loadNavPermis' -and $portalAuthText -match 'setPermis' -and $portalAuthText -notmatch 'useEffect\(\(\) => \{\s*let mounted') 'useNavPermis 应读 store 的 permis，不得自带 useEffect 请求'
$portalLoginText = ReadText (Join-Path $portalSrc 'pages\Login.tsx')
Check '登录成功即加载菜单授权' ($portalLoginText -match 'loadNavPermis\(\)') 'Login.tsx 登录成功后未调用 loadNavPermis，登录当次菜单会按默认放行'

Write-Host "`n[4g] 公共/私有权属（公共表单一真源 + 目录数据须落库）" -ForegroundColor Cyan
<# 公共表（sys_* 与审批域 biz_approval*）由 more-kit 的 publicTables 统一建表，
   子库与领域包再写一份 DDL 就是第二真源，字段漂移后同一份数据会出现两种解释。
   这里只约束「子库与领域包」，五宿主仍是公共库的合法持有者。 #>
$publicDdl = @()
foreach ($repo in $libRepos) {
    foreach ($f in (Get-Sources $repo @('*.go'))) {
        if ((ReadText $f.FullName) -match 'CREATE TABLE IF NOT EXISTS\s+`?(sys_|biz_approval)') { $publicDdl += $repo }
    }
}
Check '子库不建公共表' ($publicDdl.Count -eq 0) "越界建公共表：$(($publicDdl | Sort-Object -Unique) -join ', ')"
<# 目录数据必须落库：已落库的七个领域包，前端只保留内存容器 + hydrate 注入函数，
   源码里不得再出现「≥3 条带 id 的对象字面量」这种种子形态。 #>
$seededLibs = @{ 'more-tool' = 'Tool'; 'more-resource' = 'Resource'; 'more-confucianism' = 'Confucianism'; 'more-business' = 'Business'; 'more-education' = 'Education'; 'more-language' = 'Language'; 'more-artint' = 'Artint' }
$noHydrate = @(); $seedLeft = @()
foreach ($lib in $seededLibs.Keys) {
    $srcDir = Join-Path $root "$lib\frontend\packages\$lib\src"
    $text = ''
    foreach ($f in (Get-ChildItem -LiteralPath $srcDir -Recurse -File -ErrorAction SilentlyContinue | Where-Object { $_.Extension -in ".ts", ".tsx" })) { $text += (ReadText $f.FullName) + "`n" }
    if ($text -notmatch 'export (const|function) hydrate[A-Z]\w*') { $noHydrate += $lib }
    <# 只查承载数据的模块（*Data.ts / *Store.ts / *Catalog.ts / *Seed.ts）：
       导航登记表（*Registry.ts）里的模块 id 是界面结构，不属于落库数据。 #>
    foreach ($f in (Get-ChildItem -LiteralPath $srcDir -Recurse -File -ErrorAction SilentlyContinue | Where-Object { $_.Name -match "(Data|Store|Catalog|Seed)\.ts$" })) {
        if (([regex]::Matches((ReadText $f.FullName), "(?m)^\s*\{\s*id:\s*'").Count) -ge 3) { $seedLeft += $lib; break }
    }
}
Check '七包均由 hydrate 注入数据' ($noHydrate.Count -eq 0) "缺 hydrate 导出：$($noHydrate -join ', ')"
Check '七包无残留种子字面量' ($seedLeft.Count -eq 0) "仍有 ≥3 条 id 字面量：$($seedLeft -join ', ')"
<# 前端不得直连浏览器存储：收藏、历史、笔记、进度、偏好一律按登录账号落库，
   包内只保留内存快照，localStorage/sessionStorage 只允许出现在宿主壳的登录态里。 #>
$userStateLibs = @('more-tool', 'more-resource', 'more-confucianism', 'more-business', 'more-education', 'more-language', 'more-artint', 'more-book', 'more-coder')
$storageUsers = @()
foreach ($lib in $userStateLibs) {
    $srcDir = Join-Path $root "$lib\frontend\packages\$lib\src"
    foreach ($f in (Get-ChildItem -LiteralPath $srcDir -Recurse -File -ErrorAction SilentlyContinue | Where-Object { $_.Extension -in ".ts", ".tsx" })) {
        if ((ReadText $f.FullName) -match 'localStorage|sessionStorage') { $storageUsers += "$lib/$($f.Name)"; break }
    }
}
Check '九包前端无浏览器存储' ($storageUsers.Count -eq 0) "仍直连 localStorage/sessionStorage：$($storageUsers -join ', ')"
<# InitConfig 每仓只能有一处定义：两份会让同一进程出现两套 DBManager 与两套建表。 #>
$initDup = @()
foreach ($repo in @($repos) + $portalRepos + $libRepos) {
    $count = 0
    foreach ($f in (Get-Sources $repo @('*.go'))) { $count += ([regex]::Matches((ReadText $f.FullName), '(?m)^func InitConfig\(')).Count }
    if ($count -gt 1) { $initDup += "$repo($count)" }
}
Check 'InitConfig 每仓单写' ($initDup.Count -eq 0) "重复定义：$($initDup -join ', ')"

<# 单库防回归：每个宿主只开一个以 domains.DBName（=仓库目录名）命名的库，sys_*、审批域与业务表同库。
   双库一旦回流，container.xml 之外还会多一个业务库文件，此处直接红。
   by:Leftyer dt:2024-08-06 #>
$singleHosts = @('more', 'more-empty', 'more-daily', 'more-stocker') + $libRepos
$dualLeft = @()
foreach ($repo in $singleHosts) {
    $f = Join-Path $root "$repo\repositories\repository.go"
    $d = Join-Path $root "$repo\domains\domains.go"
    if (-not (Test-Path -LiteralPath $d)) { $d = Join-Path $root "$repo\domains\domain.go" }
    if (-not (Test-Path -LiteralPath $f)) { $dualLeft += "$repo 无 repository.go"; continue }
    $src = ReadText $f
    if ($src -match 'BizDBName') { $dualLeft += "$repo 仍声明 BizDBName" }
    if ($src -notmatch 'DBName:\s+domains\.DBName') { $dualLeft += "$repo DBName 未用 domains.DBName" }
    if ((Test-Path -LiteralPath $d) -and (ReadText $d) -match 'PublicDB\s+morekit\.DBer') { $dualLeft += "$repo 全局配置仍声明 PublicDB" }
}
Check '宿主单库且只留 DBManager 句柄' ($dualLeft.Count -eq 0) "双库回流：$($dualLeft -join ', ')"

Write-Host "`n[5] Go 门禁" -ForegroundColor Cyan
<# 默认只跑五宿主；-IncludeLibs 时把 L3 门户与 L2 十库一起纳入（11 库串行较慢） #>
$goTargets = if ($IncludeLibs) { @($repos) + $portalRepos + $productRepos } else { @($repos) + $productRepos }
$env:GOPROXY = 'https://goproxy.cn,direct'
$env:GOSUMDB = 'off'
$env:CGO_ENABLED = '1'
$env:PATH = 'C:\msys64\ucrt64\bin;' + $env:PATH
foreach ($goBin in @('C:\Program Files\Go\bin', "$env:LOCALAPPDATA\Programs\Go\bin")) { if ((Test-Path (Join-Path $goBin 'go.exe')) -and -not (Get-Command go -ErrorAction SilentlyContinue)) { $env:PATH = $goBin + ';' + $env:PATH } }
foreach ($repo in $goTargets) {
    Set-Location (Join-Path $root $repo)
    <# build 下是 wails3 生成的 android/ios 平台模板，Windows 检出按 CRLF 落地，
       gofmt 必然报格式不干净，手改会在下次检出时复原，故与 node_modules/vendor 一并排除 by:Leftyer dt:2026-12-15 #>
    $fmt = (Native { gofmt -l . } | Where-Object { $_ -notmatch 'node_modules|vendor|frontend' -and $_ -notmatch '^[\\/]?build[\\/]' })
    Check "$repo gofmt 干净" ($fmt.Count -eq 0) ($fmt -join ', ')
    $pkgs = @(Native { go list -f '{{if .GoFiles}}{{.ImportPath}}{{end}}' ./... 2>$null } | Where-Object { $_ -and $_ -notmatch 'node_modules' })
    Check "$repo go 包清单" ($pkgs.Count -gt 0) "包数 $($pkgs.Count)"
    $build = Native { go build $pkgs 2>&1 }
    Check "$repo go build" ($LASTEXITCODE -eq 0) ($build | Select-Object -Last 3 | Out-String)
    $vet = Native { go vet $pkgs 2>&1 }
    Check "$repo go vet" ($LASTEXITCODE -eq 0) ($vet | Select-Object -Last 3 | Out-String)
    <# 依赖清单可复现：go.mod/go.sum 的行尾或版本漂移在 build/vet 下完全不可见，只有 tidy -diff 能查出；
       范围先只含五宿主 + 独立产品仓（more-stocker），-IncludeLibs 的 L2/L3 库暂不纳入，
       避免历史漂移一次性全炸，观察一轮再扩 by:Leftyer dt:2026-12-23 #>
    if ((@($repos) + $productRepos) -contains $repo) {
        <# 必须 GOWORK=off：工作区模式会拿本地目录解析依赖，掩盖模块自身的 require 漂移 #>
        $prevGowork = $env:GOWORK
        $env:GOWORK = 'off'
        $td = Native { go mod tidy -diff 2>&1 }
        $env:GOWORK = $prevGowork
        Check "$repo go mod tidy 可复现" ($LASTEXITCODE -eq 0) ($td | Select-Object -First 3 | Out-String)
    }
    if (-not $SkipTest) {
        $t = Native { go test $pkgs -count=1 2>&1 }
        Check "$repo go test" ($LASTEXITCODE -eq 0) ($t | Select-String -Pattern '^(FAIL|---)' | Select-Object -Last 3 | Out-String)
    }
}
foreach ($sub in @('http', 'shell')) {
    Set-Location (Join-Path $root "more-kit\$sub")
    <# 子模块同样验依赖清单可复现；shell 的 more-kit 版本必须对齐当期 tag by:Leftyer dt:2026-12-23 #>
    $prevGowork = $env:GOWORK
    $env:GOWORK = 'off'
    $subTidy = Native { go mod tidy -diff 2>&1 }
    $env:GOWORK = $prevGowork
    Check "more-kit/$sub go mod tidy 可复现" ($LASTEXITCODE -eq 0) ($subTidy | Select-Object -First 3 | Out-String)
    $t = Native { go test ./... -count=1 2>&1 }
    Check "more-kit/$sub go test" ($LASTEXITCODE -eq 0) ($t | Select-Object -Last 3 | Out-String)
}
Write-Host "`n[5b] 静态检查门禁" -ForegroundColor Cyan
<# 未带 -IncludeLibs 时 lint 只覆盖六仓，显式提示避免被误读为全体系已检 by:Leftyer dt:2024-08-06 #>
if (-not $IncludeLibs) { Write-Host '  提示：未带 -IncludeLibs，仅校验 6 仓 lint；发布前必须带参跑全量' -ForegroundColor Yellow }
<# 配置唯一真源是 more-kit；各仓自带配置必须字节一致，防止某仓偷偷放宽。
   golangci-lint 带并行锁，同一时刻只能一个实例，这里严格串行 by:Leftyer dt:2024-08-06 #>
$lintCfg = Join-Path $root 'more-kit\.golangci.yml'
$lintExe = Join-Path $env:USERPROFILE 'go\bin\golangci-lint.exe'
if (-not (Test-Path -LiteralPath $lintExe)) {
    Check 'golangci-lint 已安装' $false '缺工具：go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0'
} else {
    $cfgText = ReadText $lintCfg
    <# 上一轮被强杀会在 %TEMP% 留下空锁文件，无进程持有时删掉，否则本段会一直等锁 by:Leftyer dt:2026-12-23 #>
    $lintLock = Join-Path $env:TEMP 'golangci-lint.lock'
    if ((Test-Path -LiteralPath $lintLock) -and -not (Get-Process -Name 'golangci-lint' -ErrorAction SilentlyContinue)) { Remove-Item -LiteralPath $lintLock -Force }
    foreach ($repo in $goTargets) {
        $lf = Join-Path $root "$repo\.golangci.yml"
        if (Test-Path -LiteralPath $lf) { Check "$repo .golangci.yml 与 more-kit 同源" ((ReadText $lf) -ceq $cfgText) '配置漂移，请直接复制 more-kit/.golangci.yml' }
    }
    foreach ($repo in $goTargets) {
        Set-Location (Join-Path $root $repo)
        $lintOut = Native { & $lintExe run --config $lintCfg --timeout 10m ./... 2>&1 }
        Check "$repo golangci-lint 0 issues" ($LASTEXITCODE -eq 0) ($lintOut | Select-Object -Last 5 | Out-String)
    }
}
$authzFile = Join-Path $root 'more-kit\pkg\unitTest\service_role_test.go'
$guarded = @()
foreach ($src in (Get-ChildItem (Join-Path $root 'more-kit\pkg\morekit') -Filter *.go -File)) {
    $cur = ''
    foreach ($line in ((ReadText $src.FullName) -split "`r?`n")) {
        if ($line -match '^func \(s \*\w+\) (\w+)\(') { $cur = $Matches[1]; continue }
        <# 包级函数（func Log / func RequireRootOrSystem 等）不进服务方法清单，遇包级函数先清归属，避免委托调用被误记到上一个方法 #>
        if ($line -match '^func \w+\(') { $cur = ''; continue }
        if ($line -match 'requirePermis\(ctx,|requireRootOrSystem\(ctx,') { if ($cur) { $guarded += $cur } }
    }
}
$guarded = @($guarded | Sort-Object -Unique)
$authzBaseline = @('AddBizApprovalFlow', 'AddBizApprovalFlowNode', 'AddSysAction', 'AddSysCategory', 'AddSysDict', 'AddSysOrg', 'AddSysRole', 'AddSysRolePermis', 'AddSysUser', 'AddSysUserOrgRole', 'BatchRemoveBizApprovalFlow', 'BatchRemoveBizApprovalFlowNode', 'BatchRemoveSysAction', 'BatchRemoveSysCategory', 'BatchRemoveSysDict', 'BatchRemoveSysLog', 'BatchRemoveSysOrg', 'BatchRemoveSysRole', 'BatchRemoveSysRolePermis', 'BatchRemoveSysUser', 'BatchRemoveSysUserOrgRole', 'BindUserOrgRoles', 'ClearByUser', 'EditBizApprovalFlow', 'EditBizApprovalFlowNode', 'EditSysAction', 'EditSysCategory', 'EditSysDict', 'EditSysLog', 'EditSysOrg', 'EditSysRole', 'EditSysRolePermis', 'EditSysUser', 'EditSysUserOrgRole', 'RemoveBizApprovalFlow', 'RemoveBizApprovalFlowNode', 'RemoveSysAction', 'RemoveSysCategory', 'RemoveSysDict', 'RemoveSysLog', 'RemoveSysOrg', 'RemoveSysRole', 'RemoveSysRolePermis', 'RemoveSysUser', 'RemoveSysUserOrgRole', 'ReplaceRolePermis', 'SaveApprovalFlow')
Check '受保护写方法清单与基线一致' (($guarded -join ',') -ceq (($authzBaseline | Sort-Object -Unique) -join ',')) '新增或删除受保护写方法需同步本脚本 $authzBaseline'
$missing = @()
if ((Test-Path $authzFile) -and $guarded.Count -gt 0) {
    <# 只在 TestAuthzRejectWithoutIdentity 函数体内找，避免同文件功能性用例把方法名带进来造成误判 #>
    $authzBody = ReadText $authzFile
    $head = $authzBody.IndexOf('func TestAuthzRejectWithoutIdentity')
    $scope = ''
    if ($head -ge 0) {
        $rest = $authzBody.Substring($head)
        $tail = $rest.IndexOf("`nfunc ")
        $scope = if ($tail -gt 0) { $rest.Substring(0, $tail) } else { $rest }
    }
    $missing = @($guarded | Where-Object { $scope -notmatch ('(?<![A-Za-z0-9_])' + [regex]::Escape($_) + '\(') })
} else { $missing = @('缺 morekit_Service_RolePermis_test.go 或被保护方法清单为空') }
Check "more-kit 授权用例覆盖 $($guarded.Count) 个受保护写方法" ($missing.Count -eq 0) ("缺失用例：" + ($missing -join ', '))
$authGroup = Join-Path $root 'more-api\handlers\authGroup.go'
$forbidden = @('/AddBizApproval', '/UpdateBizApproval', '/DeleteBizApproval', '/BatchRemoveBizApproval', '/AddBizApprovalTask', '/UpdateBizApprovalTask', '/DeleteBizApprovalTask', '/BatchRemoveBizApprovalTask', '/AddBizApprovalRecord', '/UpdateBizApprovalRecord', '/DeleteBizApprovalRecord', '/BatchRemoveBizApprovalRecord')
$leak = @()
if (Test-Path $authGroup) {
    $agBody = ReadText $authGroup
    $leak = @($forbidden | Where-Object { $agBody.Contains($_ + '`') })
} else { $leak = @('缺 more-api\handlers\authGroup.go') }
Check 'more-api 审批三表直连 CRUD 路由已移除' ($leak.Count -eq 0) ("残留路由：" + ($leak -join ', '))
$logLeak = @()
if (Test-Path $authGroup) { $logLeak = @(@('/AddSysLog', '/UpdateSysLog') | Where-Object { $agBody.Contains($_ + '`') }) } else { $logLeak = @('缺 more-api\handlers\authGroup.go') }
Check 'more-api 日志增改路由已移除' ($logLeak.Count -eq 0) ("残留路由：" + ($logLeak -join ', '))
$uiTypes = Join-Path $root 'more-ui\src\views\types.ts'
$uiBody = if (Test-Path $uiTypes) { ReadText $uiTypes } else { '缺 more-ui\src\views\types.ts' }
Check 'more-ui 视图返回契约复用 transport 类型' ($uiBody -notmatch 'interface ViewApiResult') '仍是自定义 interface，应改为 APIResult 别名'
$wrapHits = @()
$asHits = @()
$swallowHits = @()
foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
    $wrapHits += @(Get-Sources $repo '*.tsx', '*.ts' | Where-Object { $_.FullName -match '\\src\\' -and (ReadText $_.FullName) -match 'const wrap =' })
    $asHits += @(Get-Sources $repo '*.tsx', '*.ts' | Where-Object { $_.FullName -match '\\src\\' -and (ReadText $_.FullName) -match 'as Parameters<typeof' })
    $swallowHits += @(Get-Sources $repo '*.tsx', '*.ts' | Where-Object { (ReadText $_.FullName) -match 'void\s+\w+\([^;]*\);\s*return Promise\.resolve\(\)' })
}
Check '三宿主 src 不再自建 wrap 包装' ($wrapHits.Count -eq 0) ("残留文件：" + (($wrapHits | ForEach-Object { $_.Name }) -join ', '))
Check '三宿主 src 不再按实现签名断言' ($asHits.Count -eq 0) ("残留文件：" + (($asHits | ForEach-Object { $_.Name }) -join ', '))
Check '三宿主 src 不再 void 后返回空 Promise 吞错误' ($swallowHits.Count -eq 0) ("残留文件：" + (($swallowHits | ForEach-Object { $_.Name }) -join ', '))
$sortHits = @(Get-ChildItem (Join-Path $root 'more-kit\pkg\morekit') -Filter *.go -File | Where-Object { (ReadText $_.FullName).Contains('sort.Slice') })
Check 'more-kit 排序统一 slices.SortFunc' ($sortHits.Count -eq 0) ("残留文件：" + (($sortHits | ForEach-Object { $_.Name }) -join ', '))
$genUi = Join-Path $root 'more-ui\src\kitTypes.generated.ts'
$genUiText = ReadText $genUi
$splitHead = { param($t) $i = $t.IndexOf("`n"); if ($i -lt 0) { @('', '') } else { @($t.Substring(0, $i), $t.Substring($i + 1)) } }
$uiParts = & $splitHead $genUiText
Check '生成类型首行标识正确' ($uiParts[0] -match 'kitTypes\.generated\.ts') '首行文件名与目标不符，检查脚本 header'
Check '生成类型接口数保持 28' (([regex]::Matches($genUiText, '(?m)^export interface \w+ \{')).Count -eq 28) '接口数变化，检查是否重跑脚本'
Check '生成物带禁止手改标记' ($genUiText -match '禁止手改') '禁止手改标记被改'
$genScript = Join-Path $root 'more-empty\tools\gen-kit-types.ps1'
if (Test-Path $genScript) {
    $tmpA = Join-Path ([IO.Path]::GetTempPath()) ('kitgen_ui_' + [guid]::NewGuid().ToString('N') + '.ts')
    & $genScript -Targets @($tmpA) *> $null
    $regen = if (Test-Path $tmpA) { ReadText $tmpA } else { '' }
    $regenParts = & $splitHead $regen
    Check '生成类型由脚本重跑可复现' ($regenParts[1].Length -gt 0 -and $regenParts[1] -ceq $uiParts[1]) '重跑脚本产物与仓库文件不一致，文件可能被手改'
    if (Test-Path $tmpA) { [IO.File]::Delete($tmpA) }
} else { Check '生成类型由脚本重跑可复现' $false '缺 more-empty\tools\gen-kit-types.ps1' }
$kitMod = Join-Path $root 'more-kit\pkg\morekit'
$logSvc = Join-Path $kitMod 'morekit_service_sys_log.go'
$logBody = if (Test-Path $logSvc) { ReadText $logSvc } else { '' }
Check '审计日志删除经保留窗口与保留账号闸门' ($logBody -match 'const LogRetainDays = 90' -and $logBody -match 'logRemoveGuard\(ctx, \[\]string\{id\}\)' -and $logBody -match 'logRemoveGuard\(ctx, ids\)') '删除入口未走 logRemoveGuard 或保留窗口被去掉'
$permisFile = Join-Path $kitMod 'morekit_service_sys_role.go'
$permisBody = if (Test-Path $permisFile) { ReadText $permisFile } else { '' }
$sysBody = (Get-ChildItem $kitMod -Filter 'morekit_service_sys*.go' | ForEach-Object { ReadText $_.FullName }) -join "`n"
Check '身份判定统一走 UserId()' ($permisBody -notmatch 'u\.Id ==' -and $sysBody -notmatch 'u\.Id ==' -and $sysBody -notmatch 'getUserRelevantInfo\(ctx, u\.Id\)') '授权链路仍有直读影子字段 u.Id'
$globalFile = Join-Path $kitMod 'morekit_global_service.go'
$globalBody = if (Test-Path $globalFile) { ReadText $globalFile } else { '' }
Check '审计日志新增只接受系统上下文' ($logBody -match '(?s)func \(s \*SysLogService\) AddSysLog\(.*?IsSystemContext\(ctx\).*?return s\.addSysLog\(ctx, dto\)') '导出 AddSysLog 未拦非系统上下文，桌面绑定可伪造审计记录'
Check '审计日志修改仅超管或系统上下文' ($logBody -match '(?s)func \(s \*SysLogService\) EditSysLog\(.*?requireRootOrSystem\(ctx') 'EditSysLog 未加 root 闸门，持菜单权限者可改写历史审计文本'
Check '服务端记账走内部写入并保留操作人' ($globalBody -match 'ManSysLogService\(\)\.addSysLog\(ctx') 'Log 包装改走导出 AddSysLog 会丢业务上下文里的操作人'

if (-not $SkipFront) {
    Write-Host "`n[6] 前端门禁" -ForegroundColor Cyan
    <# 子库 lint 依赖各自 eslint 配置，未统一前只跑 tsc 与 vite build #>
    foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
        $null = Ensure-Bindings $repo
        Set-Location (Join-Path $root "$repo\frontend")
        $tsc = Native { npx tsc --noEmit 2>&1 }
        Check "$repo tsc" ($LASTEXITCODE -eq 0) ($tsc | Select-Object -First 3 | Out-String)
        $lint = Native { npx eslint . --max-warnings 0 2>&1 }
        Check "$repo eslint" ($LASTEXITCODE -eq 0) ($lint | Select-Object -Last 3 | Out-String)
        $vite = Native { npx vite build 2>&1 }
        Check "$repo vite build" ($LASTEXITCODE -eq 0) ($vite | Select-String -Pattern 'error' | Select-Object -First 3 | Out-String)
    }
    if ($IncludeLibs) {
        foreach ($repo in @($portalRepos) + $productRepos) {
            $null = Ensure-Bindings $repo
            Set-Location (Join-Path $root "$repo\frontend")
            $tsc = Native { npx tsc --noEmit 2>&1 }
            Check "$repo tsc" ($LASTEXITCODE -eq 0) ($tsc | Select-Object -First 3 | Out-String)
            $vite = Native { npx vite build 2>&1 }
            Check "$repo vite build" ($LASTEXITCODE -eq 0) ($vite | Select-String -Pattern 'error' | Select-Object -First 3 | Out-String)
        }
    }
}

Write-Host ""
if ($script:bad -eq 0) { Write-Host "全部通过（0 项失败）" -ForegroundColor Green; exit 0 }
Write-Host ("失败 " + $script:bad + " 项，先修再提交") -ForegroundColor Red
exit 1
