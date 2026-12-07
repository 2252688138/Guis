# prepare-jiagu.ps1 —— 抽取「APK 加固工具包（Windows 必需子集）」到目标目录
#
# 两种用法：
#   1) 打包用（安装器内置）：.\installer\prepare-jiagu.ps1            # 默认 -> dist\jiagu
#   2) 补装到已安装目录（免重装）：.\installer\prepare-jiagu.ps1 -Dest "E:\极·慧\jiagu"
#
# 只保留 Windows 侧需要的东西（约 5.2MB）：
#   pack.jar                加固主程序（-apk / -key / -kp / -alias / -ap）
#   bin\win\**              签名与对齐工具（apksigner.bat / zipalign.exe / find_java*.exe / lib\*.jar）
#   bin\classes.dex         壳 dex（注入 APK）
#   bin\jni\**\libjiagu.so  壳 so（按 ABI 注入）
# 丢掉：bin\linux\**（约 3.3MB，Windows 用不到）等。
#
# 源目录自动探测（第一个找到 pack.jar 的生效），也可用 -Source 指定：
#   <当前目录>\bin\plugin\jiagu、H:\JIMaX\bin\plugin\jiagu、<各盘符>\JIMaX\bin\plugin\jiagu、
#   <程序目录>\jiagu、<LOCALAPPDATA>\Programs\*\jiagu、<LOCALAPPDATA>\JiMaX\bin\plugin\jiagu

param(
    [string]$Source = '',
    [string]$Dest = 'dist\jiagu'
)

$ErrorActionPreference = 'Stop'

function Test-JiaguSrc([string]$dir) {
    if (-not $dir) { return $false }
    return (Test-Path -LiteralPath (Join-Path $dir 'pack.jar'))
}

function Find-JiaguSrc {
    $cands = New-Object System.Collections.Generic.List[string]
    if ($Source) { $cands.Add($Source) }
    $cands.Add((Join-Path $PWD 'bin\plugin\jiagu'))
    $cands.Add((Join-Path $PSScriptRoot '..\dist\jiagu'))
    $cands.Add('H:\JIMaX\bin\plugin\jiagu')
    foreach ($d in @('C', 'D', 'E', 'F', 'G')) {
        $cands.Add(("{0}:\JIMaX\bin\plugin\jiagu" -f $d))
        $cands.Add(("{0}:\极·慧\bin\plugin\jiagu" -f $d))
    }
    if ($env:LOCALAPPDATA) {
        $cands.Add((Join-Path $env:LOCALAPPDATA 'JiMaX\bin\plugin\jiagu'))
        $cands.Add((Join-Path $env:LOCALAPPDATA 'Programs\JiMaX\bin\plugin\jiagu'))
        # 已安装的 ds / 极·慧：<安装目录>\jiagu 本身就是抽取结果，可直接复用
        $cands.Add((Join-Path $env:LOCALAPPDATA 'Programs\deepseek\jiagu'))
    }
    if ($env:JIMAX_JIAGU_JAR) {
        $cands.Add((Split-Path -Parent $env:JIMAX_JIAGU_JAR))
    }
    foreach ($c in $cands) {
        if (Test-JiaguSrc $c) { return (Resolve-Path -LiteralPath $c).Path }
    }
    return ''
}

$src = Find-JiaguSrc
if (-not $src) {
    Write-Host '[jiagu] 未找到 pack.jar：请用 -Source 指向包含 pack.jar 的加固目录。' -ForegroundColor Yellow
    Write-Host '        常见位置：<JiMaX 安装目录>\bin\plugin\jiagu\pack.jar' -ForegroundColor Yellow
    Write-Host '        若安装目录已有 jiagu\pack.jar，也可直接 -Source "<安装目录>\jiagu"' -ForegroundColor Yellow
    exit 2
}
Write-Host "[jiagu] 源目录：$src" -ForegroundColor DarkGray

# 目标目录重建，避免上一版残留 linux/ 等无用文件
if (Test-Path -LiteralPath $Dest) {
    Remove-Item -LiteralPath $Dest -Recurse -Force
}
New-Item -ItemType Directory -Path $Dest -Force | Out-Null

function Copy-Rel([string]$rel) {
    $srcPath = Join-Path $src $rel
    if (-not (Test-Path -LiteralPath $srcPath)) {
        Write-Warning "跳过缺失项：$rel"
        return
    }
    $dstPath = Join-Path $Dest $rel
    New-Item -ItemType Directory -Path (Split-Path -Parent $dstPath) -Force | Out-Null
    Copy-Item -LiteralPath $srcPath -Destination $dstPath -Recurse -Force
}

Copy-Rel 'pack.jar'
Copy-Rel 'bin\win'
Copy-Rel 'bin\classes.dex'
Copy-Rel 'bin\jni'
# 旧版本把工具放在 bin\lib 下（无 win 子目录）时也带一份，兼容不同分发
if (-not (Test-Path -LiteralPath (Join-Path $src 'bin\win'))) {
    Copy-Rel 'bin\lib'
}

$files = Get-ChildItem -LiteralPath $Dest -Recurse -File
$sum = ($files | Measure-Object Length -Sum).Sum
Write-Host ("[jiagu] {0} 个文件  {1:N2} MB  ->  {2}" -f $files.Count, ($sum / 1MB), (Resolve-Path $Dest)) -ForegroundColor Cyan
