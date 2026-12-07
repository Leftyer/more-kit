<#
check-sync.ps1 防漂移总闸：五仓关键不变量 + 门禁一遍过
脚本放在 more-kit/tools 下，工作区根目录即其上一级
用法：pwsh -File more-kit\tools\check-sync.ps1 [-SkipFront] [-SkipTest]
#>

param([switch]$SkipFront, [switch]$SkipTest)

$ErrorActionPreference = 'Stop'
$root = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$repos = @('more-kit', 'more-api', 'more-web', 'more-empty', 'more-daily')
$script:bad = 0

function Check($name, $ok, $detail) {
    if ($ok) { Write-Host ("  [PASS] " + $name) -ForegroundColor Green }
    else { Write-Host ("  [FAIL] " + $name + " -> " + $detail) -ForegroundColor Red; $script:bad++ }
}

function Get-Sources($repo, $patterns) {
    $base = Join-Path $root $repo
    Get-ChildItem $base -Recurse -File -Include $patterns -ErrorAction SilentlyContinue |
        Where-Object { $_.FullName -notmatch '\\(node_modules|bindings|dist|wwwroot|\.git)\\' }
}

Write-Host "`n[1] 硬编码日期哨兵（2024-08-06 之外的新日期不得出现）" -ForegroundColor Cyan
foreach ($repo in $repos) {
    $hits = @()
    foreach ($f in Get-Sources $repo @('*.go', '*.ts', '*.tsx')) {
        $m = Select-String -LiteralPath $f.FullName -Pattern '20(25|26)-\d{2}-\d{2}' -AllMatches -ErrorAction SilentlyContinue
        if ($m) { $hits += ($f.FullName.Replace($root + '\', '') + ':' + $m[0].LineNumber) }
    }
    Check "$repo 无 2025/2026 硬编码日期" ($hits.Count -eq 0) ($hits -join ', ')
}

Write-Host "`n[2] admin 口令与种子单一真源" -ForegroundColor Cyan
$kitSeed = Join-Path $root 'more-kit\pkg\morekit\morekit_seed.go'
$seedText = Get-Content -LiteralPath $kitSeed -Raw
Check 'kit 种子含 admin 摘要' ($seedText -match '\$2a\$10\$wpfBlj4xbSN6mtD/U8hHv\.8U2st5D/yPMNWG3sNWFS\.Fk5I\.BF8Ae') 'seedPwdAdmin 不是既定摘要'
Check 'kit 种子日期为 2024-08-06' ($seedText -match '2024-08-06 10:00:00') 'seedTime 被改'
$oldPwd = @()
foreach ($repo in $repos) {
    foreach ($f in Get-Sources $repo @('*.go', '*.md', '*.ts', '*.tsx')) {
        if (Select-String -LiteralPath $f.FullName -Pattern 'admin123' -Quiet) { $oldPwd += $f.FullName.Replace($root + '\', '') }
    }
}
Check '全仓无 admin123 残留' ($oldPwd.Count -eq 0) ($oldPwd -join ', ')

Write-Host "`n[3] 审批默认关闭链路" -ForegroundColor Cyan
$boot = Get-Content -LiteralPath (Join-Path $root 'more-kit\pkg\morekit\morekit_bootstrap.go') -Raw
Check 'EnableApproval 默认 false' ($boot -match '(?m)^\s*EnableApproval bool\s*$') '开关默认值被改动'
Check '开关字典默认 0' ($seedText -match "'approval_enabled', '0'") '字典默认值不是 0'
Check 'kit 有 approvalBlocked 门禁' ((Get-Content -LiteralPath (Join-Path $root 'more-kit\pkg\morekit\morekit_service_biz_approval.go') -Raw) -match 'func approvalBlocked') '门禁函数缺失'

Write-Host "`n[4] 依赖版本一致" -ForegroundColor Cyan
$kitVersions = @()
foreach ($repo in @('more-api', 'more-web', 'more-empty', 'more-daily')) {
    $gomod = Get-Content -LiteralPath (Join-Path $root "$repo\go.mod") -Raw
    $m = [regex]::Match($gomod, 'gitee\.com/Leftyer/more-kit v([0-9.]+)')
    $kitVersions += "$repo=$($m.Groups[1].Value)"
}
Check '四个宿主 more-kit 版本一致' (($kitVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($kitVersions -join ', ')
$httpVersions = @()
$shellVersions = @()
foreach ($repo in @('more-api', 'more-web', 'more-empty', 'more-daily')) {
    $gomod = Get-Content -LiteralPath (Join-Path $root "$repo\go.mod") -Raw
    $h = [regex]::Match($gomod, 'gitee\.com/Leftyer/more-kit/http v([0-9.]+)')
    $s = [regex]::Match($gomod, 'gitee\.com/Leftyer/more-kit/shell v([0-9.]+)')
    if ($h.Success) { $httpVersions += "$repo=$($h.Groups[1].Value)" }
    if ($s.Success) { $shellVersions += "$repo=$($s.Groups[1].Value)" }
    Check "$repo 子模块依赖唯一" (($h.Success -xor $s.Success)) '同一宿主混用 http 与 shell，或两者都缺'
}
Check 'http 子模块版本一致' (($httpVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($httpVersions -join ', ')
Check 'shell 子模块版本一致' (($shellVersions | ForEach-Object { $_.Split('=')[1] } | Sort-Object -Unique).Count -eq 1) ($shellVersions -join ', ')
$uiSpecs = @()
foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
    $pkg = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\package.json") -Raw | ConvertFrom-Json
    $uiSpecs += $pkg.dependencies.'@more/ui'
    $tgz = ($pkg.dependencies.'@more/ui' -replace '^file:', '')
    Check "$repo vendor tarball 存在" (Test-Path (Join-Path $root "$repo\frontend\$tgz")) "vendor tarball 缺失：$tgz"
    $apiText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\utils\api.ts") -Raw
    Check "$repo 已注册 MoreTransport" ($apiText -match 'configureTransport\(\{') 'api.ts 未调用 configureTransport'
    $authText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\store\auth.ts") -Raw
    Check "$repo 认证走共享实现" ($authText -match 'createAuthStore' -and $authText -notmatch 'localforage') 'store/auth.ts 仍自带实现'
    foreach ($shim in @('components\TabBarPlugin.tsx', 'components\ActivityBarPlugin.tsx', 'components\Layout\KitViewLayout.tsx', 'components\appViewStyle.tsx', 'components\Layout\HeaderLayout.tsx', 'components\UserInfoPlugin.tsx', 'components\UpPwdPlugin.tsx', 'components\UpgradeVersionPlugin.tsx', 'components\CaptchaPlugin.tsx', 'components\ExportPlugin.tsx')) {
        $shimText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\$shim") -Raw
        $ok = $shimText -match "@more/ui" -and ($shimText.Length -lt 2400 -or $shimText -match 'BASE_VIEW_STYLE')
        Check "$repo $shim 走共享实现" $ok '该文件又长出本地实现'
    }
    $utilText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\utils\util.ts") -Raw
    $utilOk = $utilText -notmatch 'const CAPTCHA_POOL|export const captchaUtil =|export const exportUtility =|export const EXPORT_FORMAT_OPTIONS =|export const PLACEHOLDER ='
    Check "$repo utils/util.ts 展示层走共享实现" $utilOk 'utils/util.ts 又长出占位符/验证码/导出实现'
    $domainOk = $utilText -notmatch 'export const MENU_TAG =|export const ACT_CODE =|export const RES_TYPE_MAP|export const LEVEL_MAP|export const STATUS_MAP|export const APPROVAL_STATUS_MAP|export const DOC_STATUS =|export const ACT_CODE'
    Check "$repo utils/util.ts 领域映射走共享实现" $domainOk 'utils/util.ts 又长出菜单标签/动作码/状态映射'
    $tableOk = $utilText -notmatch 'export const indexColumn =|export const pagePagination =|export const confirmDelete =|export const dtoRows =|export const resData =|export interface TreeOption|export const buildTreeData ='
    Check "$repo utils/util.ts 表格工具走共享实现" $tableOk 'utils/util.ts 又长出分页/序号/确认框/树构建'
    $mainText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\main.tsx") -Raw
    Check "$repo main.tsx 先注册传输再初始化认证" ($mainText -match "import '\./utils/api';") 'main.tsx 缺少 api 副作用导入，刷新会退登录'
    foreach ($view in @('SettingView\LogInfoView.tsx', 'SettingView\DictInfoView.tsx', 'SettingView\ActionInfoView.tsx', 'SettingView\UserInfoView.tsx', 'SettingView\RoleInfoView.tsx', 'SettingView\OrgInfoView.tsx', 'SettingView\MenuInfoView.tsx', 'ApprovalView\ApprovalFlowView.tsx', 'ApprovalView\ApprovalTaskView.tsx', 'ApprovalView\ApprovalRecordView.tsx')) {
        $viewText = Get-Content -LiteralPath (Join-Path $root "$repo\frontend\src\pages\$view") -Raw
        $viewOk = $viewText -match '@more/ui' -and $viewText.Length -lt 2200
        Check "$repo $view 走共享实现" $viewOk '该页面又长出本地实现'
    }
}
Check '三端 @more/ui 声明一致' (($uiSpecs | Sort-Object -Unique).Count -eq 1) ($uiSpecs -join ', ')
Check 'more-ui 传输接口存在' (Test-Path (Join-Path $root 'more-ui\src\transport.ts')) 'more-ui/src/transport.ts 缺失'
Check 'more-ui 视觉令牌存在' (Test-Path (Join-Path $root 'more-ui\src\tokens.ts')) 'more-ui/src/tokens.ts 缺失'

Write-Host "`n[5] Go 门禁" -ForegroundColor Cyan
$env:GOPROXY = 'https://goproxy.cn,direct'
$env:GOSUMDB = 'off'
$env:CGO_ENABLED = '1'
$env:PATH = 'C:\msys64\ucrt64\bin;' + $env:PATH
foreach ($goBin in @('C:\Program Files\Go\bin', "$env:LOCALAPPDATA\Programs\Go\bin")) { if ((Test-Path (Join-Path $goBin 'go.exe')) -and -not (Get-Command go -ErrorAction SilentlyContinue)) { $env:PATH = $goBin + ';' + $env:PATH } }
foreach ($repo in $repos) {
    Set-Location (Join-Path $root $repo)
    $fmt = (gofmt -l . | Where-Object { $_ -notmatch 'node_modules|vendor|frontend' })
    Check "$repo gofmt 干净" ($fmt.Count -eq 0) ($fmt -join ', ')
    $build = go build ./... 2>&1
    Check "$repo go build" ($LASTEXITCODE -eq 0) ($build | Select-Object -Last 3 | Out-String)
    $vet = go vet ./... 2>&1
    Check "$repo go vet" ($LASTEXITCODE -eq 0) ($vet | Select-Object -Last 3 | Out-String)
    if (-not $SkipTest) {
        $t = go test ./... -count=1 2>&1
        Check "$repo go test" ($LASTEXITCODE -eq 0) ($t | Select-String -Pattern '^(FAIL|---)' | Select-Object -Last 3 | Out-String)
    }
}
foreach ($sub in @('http', 'shell')) {
    Set-Location (Join-Path $root "more-kit\$sub")
    $t = go test ./... -count=1 2>&1
    Check "more-kit/$sub go test" ($LASTEXITCODE -eq 0) ($t | Select-Object -Last 3 | Out-String)
}

if (-not $SkipFront) {
    Write-Host "`n[6] 前端门禁" -ForegroundColor Cyan
    foreach ($repo in @('more-web', 'more-empty', 'more-daily')) {
        Set-Location (Join-Path $root "$repo\frontend")
        $tsc = npx tsc --noEmit 2>&1
        Check "$repo tsc" ($LASTEXITCODE -eq 0) ($tsc | Select-Object -First 3 | Out-String)
        $lint = npx eslint . --max-warnings 0 2>&1
        Check "$repo eslint" ($LASTEXITCODE -eq 0) ($lint | Select-Object -Last 3 | Out-String)
        $vite = npx vite build 2>&1
        Check "$repo vite build" ($LASTEXITCODE -eq 0) ($vite | Select-String -Pattern 'error' | Select-Object -First 3 | Out-String)
    }
}

Write-Host ""
if ($script:bad -eq 0) { Write-Host "全部通过（0 项失败）" -ForegroundColor Green; exit 0 }
Write-Host ("失败 " + $script:bad + " 项，先修再提交") -ForegroundColor Red
exit 1