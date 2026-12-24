<#
.SYNOPSIS
    生成一份更新发布目录：产物裸二进制 + update.json 更新清单（见 doc/packaging.md 第三节）。
.DESCRIPTION
    从 bin/ 取 wails3 build 的产物，复制为 <应用名>-windows-amd64.exe，
    计算 SHA-256 并生成 update.json。把生成的整个目录上传到更新托管处即可。
    前提：已经把 internal/config/config.go 等三处版本号改为新版本并执行过 wails3 build。
.EXAMPLE
    .\scripts\publish-update.ps1 -Version 0.2.0 -Notes "修复若干问题，新增托盘菜单"
#>
param(
    # 新版本号（不带 v 前缀，需与 internal/config/config.go 的 Version 一致）
    [Parameter(Mandatory)][string]$Version,
    # 更新说明，展示在应用的更新窗口里
    [string]$Notes = "",
    # 输出目录（整个目录上传到更新托管处）
    [string]$OutDir = ".\update-dist",
    # 应用名（与 Taskfile.yml 的 APP_NAME 一致，决定 bin 下的产物文件名）
    [string]$AppName = "app-template"
)

$ErrorActionPreference = "Stop"

$exe = Join-Path $PSScriptRoot "..\bin\$AppName.exe"
if (-not (Test-Path $exe -PathType Leaf)) {
    throw "找不到构建产物 $exe，请先执行 wails3 build"
}

# 产物命名含 os 与 arch，便于人工辨认（清单里另有 platform/arch 字段做匹配）
$artifactName = "$AppName-windows-amd64.exe"
New-Item -ItemType Directory -Path $OutDir -Force | Out-Null
$artifact = Join-Path $OutDir $artifactName
Copy-Item $exe $artifact -Force

# SHA-256 → 字节 → base64（清单中的 digest 为 base64 编码的原始哈希）
$hex = (Get-FileHash -Algorithm SHA256 $artifact).Hash
$hashBytes = [byte[]]::new($hex.Length / 2)
for ($i = 0; $i -lt $hashBytes.Length; $i++) {
    $hashBytes[$i] = [Convert]::ToByte($hex.Substring($i * 2, 2), 16)
}
$digest = [Convert]::ToBase64String($hashBytes)

$manifest = [ordered]@{
    schemaVersion = 1
    version       = $Version
    name          = "$AppName $Version"
    notes         = $Notes
    publishedAt   = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ssK")
    artifacts     = @(
        [ordered]@{
            platform   = "windows"
            arch       = "amd64"
            # 相对路径：相对清单地址解析，产物与清单放同一目录即可
            url        = $artifactName
            filename   = $artifactName
            filetype   = "exe"
            size       = (Get-Item $artifact).Length
            digestAlgo = "sha256"
            digest     = $digest
        }
    )
}

# 清单必须是 UTF-8（无 BOM），否则应用端 JSON 解析失败
[System.IO.File]::WriteAllText(
    (Resolve-Path $OutDir).Path + "\update.json",
    ($manifest | ConvertTo-Json -Depth 5),
    [System.Text.UTF8Encoding]::new($false))

Write-Host "已生成更新发布目录：$((Resolve-Path $OutDir).Path)"
Get-ChildItem $OutDir | ForEach-Object { Write-Host "  $($_.Name)  $([math]::Round($_.Length / 1MB, 2)) MB" }
