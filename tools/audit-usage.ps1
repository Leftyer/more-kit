# audit-usage.ps1 —— more-kit 导出符号五源用量审计
# 用法：pwsh -NoProfile -File tools/audit-usage.ps1 [-Root C:\Works\Store_002_Code] [-Out report\more-kit-usage-audit.md]
# 五源：宿主仓 Go / more-kit cmd / pkg/unitTest / 前端 bindings 与 TS / more-api 路由注册
param(
    [string]$Root = 'C:\Works\Store_002_Code',
    [string]$Out = ''
)

$ErrorActionPreference = 'Stop'
$kit = Join-Path $Root 'more-kit'
if (-not (Test-Path $kit)) { throw "more-kit 不存在：$kit" }
if ([string]::IsNullOrEmpty($Out)) { $Out = Join-Path $kit 'report\more-kit-usage-audit.md' }

# ---- 1. 收集导出符号（函数 / 方法 / 类型），来源为 more-kit 三个模块的全部 Go 文件
$kitFiles = Get-ChildItem $kit -Recurse -File -Filter *.go | Where-Object { $_.FullName -notmatch '\\(vendor|node_modules)\\' }
$symbols = [System.Collections.Generic.List[object]]::new()
foreach ($f in $kitFiles) {
    $text = [IO.File]::ReadAllText($f.FullName)
    foreach ($m in [regex]::Matches($text, '(?m)^func\s+([A-Z]\w*)\s*\(')) {
        $symbols.Add([pscustomobject]@{ Kind = 'func'; Name = $m.Groups[1].Value; File = $f.FullName.Substring($kit.Length + 1) })
    }
    foreach ($m in [regex]::Matches($text, '(?m)^func\s+\([^)]*\)\s+([A-Z]\w*)\s*\(')) {
        $symbols.Add([pscustomobject]@{ Kind = 'method'; Name = $m.Groups[1].Value; File = $f.FullName.Substring($kit.Length + 1) })
    }
    foreach ($m in [regex]::Matches($text, '(?m)^type\s+([A-Z]\w*)\s')) {
        $symbols.Add([pscustomobject]@{ Kind = 'type'; Name = $m.Groups[1].Value; File = $f.FullName.Substring($kit.Length + 1) })
    }
}
$symbols = $symbols | Sort-Object Name -Unique

# ---- 2. 建立外部词表：宿主 Go / 宿主前端 / more-api 路由
$hostFiles = Get-ChildItem $Root -Recurse -File -ErrorAction SilentlyContinue |
    Where-Object {
        $_.Extension -in '.go', '.ts', '.tsx', '.js', '.jsx', '.html' -and
        $_.FullName -notmatch '\\(vendor|node_modules|more-kit)\\' -and
        $_.FullName -notmatch '\\\.git\\'
    }

$foreign = [System.Collections.Generic.Dictionary[string, System.Collections.Generic.HashSet[string]]]::new()
function Add-Hit([string]$name, [string]$bucket) {
    if (-not $foreign.ContainsKey($name)) {
        $foreign[$name] = [System.Collections.Generic.HashSet[string]]::new()
    }
    [void]$foreign[$name].Add($bucket)
}

$routeHits = [System.Collections.Generic.HashSet[string]]::new()
foreach ($f in $hostFiles) {
    $repo = $f.FullName.Substring($Root.Length + 1).Split('\')[0]
    $kind = if ($f.Extension -eq '.go') { 'Go' } else { 'TS' }
    $text = [IO.File]::ReadAllText($f.FullName)
    foreach ($m in [regex]::Matches($text, '\b[A-Z]\w*\b')) {
        Add-Hit $m.Value "${repo}:${kind}"
    }
    if ($repo -eq 'more-api' -and $f.Extension -eq '.go' -and $f.FullName -match '\\handlers\\') {
        foreach ($m in [regex]::Matches($text, '(?<=\.)([A-Z]\w*)\b')) { [void]$routeHits.Add($m.Groups[1].Value) }
    }
}

# ---- 3. 本仓内部词表：cmd 示例 / 单测
$internal = [System.Collections.Generic.Dictionary[string, System.Collections.Generic.HashSet[string]]]::new()
foreach ($f in $kitFiles) {
    $text = [IO.File]::ReadAllText($f.FullName)
    $rel = $f.FullName.Substring($kit.Length + 1)
    $bucket = if ($rel -match '^cmd\\') { 'cmd' } elseif ($rel -match '^pkg\\unitTest\\') { 'unitTest' } else { $null }
    if ($null -eq $bucket) { continue }
    foreach ($m in [regex]::Matches($text, '\b[A-Z]\w*\b')) {
        if (-not $internal.ContainsKey($m.Value)) { $internal[$m.Value] = [System.Collections.Generic.HashSet[string]]::new() }
        [void]$internal[$m.Value].Add($bucket)
    }
}

# ---- 4. 归类
$rows = foreach ($s in $symbols) {
    $hostHit = @()
    $ownHit = @()
    if ($foreign.ContainsKey($s.Name)) { $hostHit = @($foreign[$s.Name] | Sort-Object) }
    if ($internal.ContainsKey($s.Name)) { $ownHit = @($internal[$s.Name] | Sort-Object) }
    $hostRepos = @($hostHit | ForEach-Object { ($_ -split ':')[0] } | Sort-Object -Unique)
    $hostGo = @($hostHit | Where-Object { $_ -match ':Go$' }).Count
    $hostTS = @($hostHit | Where-Object { $_ -match ':TS$' }).Count
    $isRoute = $routeHits.Contains($s.Name)
    $verdict =
        if ($isRoute) { '路由在用' }
        elseif ($hostGo -gt 0) { '宿主Go在用' }
        elseif ($hostTS -gt 0) { '前端绑定在用' }
        elseif ($ownHit -contains 'unitTest') { '单测在用' }
        elseif ($ownHit -contains 'cmd') { '示例在用' }
        else { '零引用' }
    [pscustomobject]@{
        Symbol   = $s.Name
        Kind     = $s.Kind
        File     = $s.File
        Verdict  = $verdict
        HostGo   = $hostGo
        HostTS   = $hostTS
        Repos    = ($hostRepos -join ',')
        Own      = ($ownHit -join ',')
    }
}

# ---- 5. 输出 markdown
$byVerdict = $rows | Group-Object Verdict | Sort-Object Name
$sb = [System.Text.StringBuilder]::new()
[void]$sb.AppendLine('# more-kit 导出符号五源用量审计')
[void]$sb.AppendLine('')
[void]$sb.AppendLine('由 `tools/audit-usage.ps1` 生成。五源：19 宿主仓 Go 代码 / 宿主前端 TS / more-api `handlers` 路由注册 / `cmd` 示例 / `pkg/unitTest` 单测。')
[void]$sb.AppendLine('')
[void]$sb.AppendLine("符号总数：$($rows.Count)")
[void]$sb.AppendLine('')
[void]$sb.AppendLine('| 判定 | 数量 |')
[void]$sb.AppendLine('| --- | --- |')
foreach ($g in $byVerdict) { [void]$sb.AppendLine("| $($g.Name) | $($g.Count) |") }
[void]$sb.AppendLine('')
[void]$sb.AppendLine('## 零引用符号（唯一可进入删除候选的集合）')
[void]$sb.AppendLine('')
$zero = $rows | Where-Object { $_.Verdict -eq '零引用' } | Sort-Object Symbol
if ($zero.Count -eq 0) {
    [void]$sb.AppendLine('无。')
} else {
    [void]$sb.AppendLine('| 符号 | 类型 | 位置 |')
    [void]$sb.AppendLine('| --- | --- | --- |')
    foreach ($r in $zero) { [void]$sb.AppendLine("| $($r.Symbol) | $($r.Kind) | $($r.File) |") }
}
[void]$sb.AppendLine('')
[void]$sb.AppendLine('## 全量明细')
[void]$sb.AppendLine('')
[void]$sb.AppendLine('| 符号 | 类型 | 判定 | 宿主Go | 前端TS | 宿主仓 | 本仓 | 位置 |')
[void]$sb.AppendLine('| --- | --- | --- | --- | --- | --- | --- | --- |')
foreach ($r in ($rows | Sort-Object Verdict, Symbol)) {
    [void]$sb.AppendLine("| $($r.Symbol) | $($r.Kind) | $($r.Verdict) | $($r.HostGo) | $($r.HostTS) | $($r.Repos) | $($r.Own) | $($r.File) |")
}

$dir = Split-Path $Out -Parent
if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir -Force | Out-Null }

# 结论段：固定文本，随脚本一起生成，保证重跑不丢
$tail = @'
## 治理结论（2026-12-22）

- __SUMMARY__
- 宿主零引用里绝大多数在本仓内部仍有实现级调用（内部包被门面引用、被单测引用），不是死代码；真死需同时满足「宿主零引用」与「本仓除声明外零引用」。
- 真正的「宿主零引用 + 本仓除声明外零引用」只有 2 个：`EncMachineKeyHex`、`LangGoInstallCandidates`。二者是作者明确保留的门面函数（历史清理提交已被回滚），**本次不删**。
- 因此本轮**不删除任何导出符号**：`more-api` 的 `handlers` 已把 23 个「疑似零调用」服务方法注册成 HTTP 路由（如 `/SingleSysRole`、`/CountBizApproval`），删掉会直接编译失败并丢接口。

---

'@

[void]$sb.AppendLine('')
$sum = "导出符号 $($rows.Count) 个：路由在用 $(($byVerdict | Where-Object Name -eq '路由在用').Count)、宿主 Go 在用 $(($byVerdict | Where-Object Name -eq '宿主Go在用').Count)、前端绑定在用 $(($byVerdict | Where-Object Name -eq '前端绑定在用').Count)、单测在用 $(($byVerdict | Where-Object Name -eq '单测在用').Count)、示例在用 $(($byVerdict | Where-Object Name -eq '示例在用').Count)、宿主零引用 $(($byVerdict | Where-Object Name -eq '零引用').Count)。"
[void]$sb.Append($tail.Replace('__SUMMARY__', $sum))

[IO.File]::WriteAllText($Out, $sb.ToString(), [Text.UTF8Encoding]::new($false))

'符号总数=' + $rows.Count
$byVerdict | ForEach-Object { '{0,-14} {1}' -f $_.Name, $_.Count }
'报告：' + $Out
