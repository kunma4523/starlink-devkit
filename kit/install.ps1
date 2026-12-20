# 仅用户级文件。Windows PowerShell 5.1 或以上，不下载任何模块。
param([ValidateSet('install','check','preview','rollback','demo')][string]$Mode='install')
$ErrorActionPreference='Stop'
$Utf8=New-Object Text.UTF8Encoding($false)
[Console]::OutputEncoding=$Utf8
$Kit=$PSScriptRoot
$Cfg=if ($env:XDG_CONFIG_HOME) { $env:XDG_CONFIG_HOME } else { Join-Path $HOME '.config' }
if (![IO.Path]::IsPathRooted($Cfg)) { throw '请使用绝对配置路径。' }
$Record='aih/starlink-files.tsv'
$Backup=Join-Path $Cfg 'aih/starlink-backups'
$Demo=Join-Path (Split-Path (Split-Path $Kit -Parent) -Parent) 'order-practice'
function Get-StarlinkDigest([string]$File) {
    (Get-FileHash -LiteralPath $File -Algorithm SHA256).Hash.ToLowerInvariant()
}
function Test-StarlinkPath([string]$File) {
    if (Test-Path -LiteralPath $File) {
        if ((Get-Item -Force -LiteralPath $File).Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "保留链接 $File" }
    }
}
function Get-StarlinkPath([string]$Name) {
    if ($Name -notmatch '^(aih/starlink/|opencode/(skills/corp-change/|plugins/starlink-workbench/|starlink-workbench/)|opencode/commands/starlink\.md$|opencode/tui\.json$|aih/starlink-files\.tsv$)' -or $Name -match '(^|/)\.\.?(/|$)|//|[\\:]') { throw '清单含非受管路径。' }
    $File=$Cfg
    foreach ($Part in $Name.Split('/')) { $File=Join-Path $File $Part; Test-StarlinkPath $File }
    if ([IO.Directory]::Exists($File)) { throw "保留同名目录 $File" }
    return $File
}
function Copy-StarlinkFile([string]$From,[string]$To) {
    $Dir=Split-Path $To -Parent
    [void][IO.Directory]::CreateDirectory($Dir)
    $Temp=Join-Path $Dir ([guid]::NewGuid().ToString('N'))
    try {
        [IO.File]::Copy($From,$Temp)
        if ([IO.File]::Exists($To)) { [IO.File]::Replace($Temp,$To,$Temp+'.bak'); [IO.File]::Delete($Temp+'.bak') }
        else { [IO.File]::Move($Temp,$To) }
    } finally { if ([IO.File]::Exists($Temp)) { [IO.File]::Delete($Temp) } }
}
function Restore-StarlinkSnapshot([string]$Folder) {
    foreach ($Row in [IO.File]::ReadAllLines("$Folder\changes",$Utf8)) {
        $Hash,$Rel=$Row.Split([char]9,2)
        $Dest=Get-StarlinkPath $Rel
        $Original=Join-Path "$Folder\before" $Rel
        if ([IO.File]::Exists($Original)) { Copy-StarlinkFile $Original $Dest }
        else { [IO.File]::Delete($Dest) }
    }
}
Test-StarlinkPath $Cfg
Test-StarlinkPath "$Cfg\aih"
Test-StarlinkPath $Backup
Test-StarlinkPath "$Backup\latest"
$ListFile=Get-StarlinkPath $Record
if ($Mode -eq 'check') {
    if (![IO.File]::Exists($ListFile)) { throw '请先安装。' }
    foreach ($Line in [IO.File]::ReadAllLines($ListFile,$Utf8)) {
        $Hash,$Rel=$Line.Split([char]9,2)
        $Dest=Get-StarlinkPath $Rel
        if (![IO.File]::Exists($Dest) -or (Get-StarlinkDigest $Dest) -ne $Hash) { throw "缺失或手改 $Rel" }
    }
    'Starlink 本机文件自检通过。'
    exit
}
if ($Mode -eq 'demo' -and (Test-Path -LiteralPath $Demo)) {
    Test-StarlinkPath $Demo
    if (![IO.File]::Exists("$Demo\.aih-practice") -or [IO.File]::ReadAllText("$Demo\.aih-practice").Trim() -ne 'order-query-v1') { throw "已有同名目录，未改动 $Demo" }
}
$Lock=$null
$Writing=$false
try {
    if ($Mode -ne 'preview') {
        [void][IO.Directory]::CreateDirectory("$Cfg\aih")
        $Lock=[IO.File]::Open("$Cfg\aih\.starlink-install.lock",[IO.FileMode]::CreateNew,[IO.FileAccess]::Write,[IO.FileShare]::None)
    }
    if ($Mode -eq 'rollback') {
        if (![IO.File]::Exists("$Backup\latest")) { throw '暂无快照。' }
        $Key=[IO.File]::ReadAllText("$Backup\latest").Trim()
        if ($Key -notmatch '^v1\.[34]\.[a-z0-9]+$') { throw '快照无效。' }
        $Snap=Join-Path $Backup $Key
        Test-StarlinkPath $Snap
        foreach ($Row in [IO.File]::ReadAllLines("$Snap\changes",$Utf8)) {
            $Hash,$Rel=$Row.Split([char]9,2)
            $Dest=Get-StarlinkPath $Rel
            if (![IO.File]::Exists($Dest) -or (Get-StarlinkDigest $Dest) -ne $Hash) { throw "升级后有手改，停止回退 $Rel" }
        }
        Restore-StarlinkSnapshot $Snap
        if ([IO.File]::Exists("$Snap\previous")) { Copy-StarlinkFile "$Snap\previous" "$Backup\latest" } else { [IO.File]::Delete("$Backup\latest") }
        '已回退上次安装，保留资料、进度和练习。'
        return
    }
    $Known=@([IO.File]::ReadAllLines("$Kit\legacy.tsv",$Utf8))
    if ([IO.File]::Exists($ListFile)) { $Known+=@([IO.File]::ReadAllLines($ListFile,$Utf8)) }
    $Native='windows-amd64.exe'
    if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { $Native='windows-arm64.exe' }
    $Changes=@()
    $Managed=@()
    foreach ($Line in [IO.File]::ReadAllLines("$Kit\manifest.tsv",$Utf8)) {
        $Hash,$Rel=$Line.Split([char]9,2)
        $Dest=Get-StarlinkPath $Rel
        if ($Rel -like 'aih/starlink/native/*' -and $Rel -ne "aih/starlink/native/$Native") { continue }
        $Source=Join-Path "$Kit\payload" $Rel
        Test-StarlinkPath $Source
        if ((Get-StarlinkDigest $Source) -ne $Hash) { throw "安装包不完整 $Rel" }
        if ($Rel -eq 'opencode/tui.json' -and ((Test-Path -LiteralPath "$Cfg\opencode\tui.jsonc") -or ([IO.File]::Exists($Dest) -and $Known -cnotcontains $Line))) {
            '已保留原 TUI 设置。若 1.x 首页未出现，请用 /starlink 我的任务。'
            continue
        }
        $Managed+=$Line
        if ([IO.File]::Exists($Dest)) {
            $Was=Get-StarlinkDigest $Dest
            if ($Was -eq $Hash) { continue }
            if ($Known -cnotcontains ($Was+[char]9+$Rel)) { throw "同名文件有手改，未覆盖 $Rel" }
        }
        $Changes+=$Line
    }
    $ListText=($Managed -join [char]10)+[char]10
    $Hasher=[Security.Cryptography.SHA256]::Create()
    try { $ListHash=[BitConverter]::ToString($Hasher.ComputeHash($Utf8.GetBytes($ListText))).Replace('-','').ToLowerInvariant() }
    finally { $Hasher.Dispose() }
    if (![IO.File]::Exists($ListFile) -or (Get-StarlinkDigest $ListFile) -ne $ListHash) { $Changes+=($ListHash+[char]9+$Record) }
    if ($Mode -eq 'preview') { $Changes | ForEach-Object { $_.Split([char]9,2)[1] }; '仅预览，未改动。'; return }
    if ($Changes.Count) {
        $Key='v1.4.'+[guid]::NewGuid().ToString('N')
        $Snap=Join-Path $Backup $Key
        [void][IO.Directory]::CreateDirectory($Snap)
        if ([IO.File]::Exists("$Backup\latest")) { [IO.File]::Copy("$Backup\latest","$Snap\previous") }
        [IO.File]::WriteAllLines("$Snap\changes",[string[]]$Changes,$Utf8)
        [IO.File]::WriteAllText("$Snap\manifest",$ListText,$Utf8)
        foreach ($Row in $Changes) {
            $Rel=$Row.Split([char]9,2)[1]
            $Dest=Get-StarlinkPath $Rel
            if ([IO.File]::Exists($Dest)) { Copy-StarlinkFile $Dest (Join-Path "$Snap\before" $Rel) }
        }
        $Writing=$true
        foreach ($Row in $Changes) {
            $Rel=$Row.Split([char]9,2)[1]
            $Source=if ($Rel -eq $Record) { "$Snap\manifest" } else { Join-Path "$Kit\payload" $Rel }
            Copy-StarlinkFile $Source (Get-StarlinkPath $Rel)
        }
        [IO.File]::WriteAllText("$Snap\key",$Key,$Utf8)
        Copy-StarlinkFile "$Snap\key" "$Backup\latest"
        $Writing=$false
        'Starlink DevKit 1.4 已安装。'
    } else { '已是当前版本，无需改动。' }
    if ($Mode -eq 'demo') {
        if (![IO.Directory]::Exists($Demo)) {
            Copy-Item -LiteralPath "$Kit\..\测试\编码练习\初始项目" -Destination $Demo -Recurse -Force
            [IO.File]::WriteAllText("$Demo\.aih-practice",'order-query-v1',$Utf8)
        }
        "请在 OpenCode 打开 $Demo"
        '输入 /starlink 开始第一个任务'
    } else {
        '重启 OpenCode，用 /starlink 我的任务 或直接输入 /starlink 加开发需求。'
    }
} catch {
    if ($Writing) { Restore-StarlinkSnapshot $Snap }
    throw
} finally {
    if ($null -ne $Lock) { $Lock.Dispose(); [IO.File]::Delete("$Cfg\aih\.starlink-install.lock") }
}
