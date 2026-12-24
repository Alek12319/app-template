<#
.SYNOPSIS
    从本模板一键创建一个新项目。

.DESCRIPTION
    做五件事：
      1. 复制模板（自动排除 node_modules / dist / bin / .task / bindings 等工程产物）
      2. 全量替换身份 token：changeme -> Go module 名；app-template -> 应用名
      3. go mod tidy + 重新生成前端 bindings
      4. 安装前端依赖（npm install）
      5. 完整构建验证（wails3 build DEV=true）

    脚本本身也会被复制到新项目并完成 token 替换，因此新项目可以继续派生下一个项目。

.EXAMPLE
    ./scripts/new-project.ps1 -Name my-tool

.EXAMPLE
    ./scripts/new-project.ps1 -Name my-tool -Module github.com/me/my-tool -Dest D:\Projects\my-tool
#>
param(
    # 应用名：二进制名 / 窗口名 / 数据目录名 / 安装包名（小写字母、数字、中划线）
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[a-z][a-z0-9\-]*$')]
    [string]$Name,

    # Go module 名，默认与应用名一致（保持简短，前端 bindings 导入路径也会用它）
    [string]$Module = $Name,

    # 目标目录，默认创建在模板仓库的同级目录下
    [string]$Dest = "",

    # 跳过依赖安装与 bindings 生成（只做复制 + 改名）
    [switch]$SkipInstall,

    # 跳过最终构建验证
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'
$templateRoot = Split-Path $PSScriptRoot -Parent

if (-not $Dest) {
    $Dest = Join-Path (Split-Path $templateRoot -Parent) $Name
}
if (Test-Path $Dest) {
    throw "目标目录已存在：$Dest"
}

Write-Host "==> 创建新项目" -ForegroundColor Cyan
Write-Host "    应用名:   $Name"
Write-Host "    Go module: $Module"
Write-Host "    目标目录: $Dest"

# ---------- 1. 复制模板（排除工程产物） ----------
Write-Host "`n==> [1/5] 复制模板文件..." -ForegroundColor Cyan

# /XD 按目录名在任意层级排除；/XF 按文件名排除
robocopy $templateRoot $Dest /E `
    /XD node_modules dist bin .task bindings .git `
    /XF *.exe | Out-Null
if ($LASTEXITCODE -ge 8) {
    throw "robocopy 复制失败，退出码：$LASTEXITCODE"
}

# ---------- 2. 替换身份 token ----------
Write-Host "==> [2/5] 替换身份信息..." -ForegroundColor Cyan

# 全量扫描文本文件（自动跳过二进制文件），不枚举扩展名，
# 避免遗漏 go.mod / plist / xml / 无扩展名文件等特殊类型
$replaced = 0
Get-ChildItem $Dest -Recurse -File | ForEach-Object {
    $bytes = [System.IO.File]::ReadAllBytes($_.FullName)

    # 前 8KB 含 null 字节视为二进制文件，跳过
    $checkLen = [Math]::Min(8192, $bytes.Length)
    $isBinary = $false
    for ($i = 0; $i -lt $checkLen; $i++) {
        if ($bytes[$i] -eq 0) { $isBinary = $true; break }
    }
    if ($isBinary) { return }

    $text = [System.Text.Encoding]::UTF8.GetString($bytes)
    $new = $text.Replace('changeme', $Module).
                 Replace('app-template', $Name).
                 Replace('Wails + Vue + TS', $Name).
                 Replace('"name": "frontend"', '"name": "' + $Name + '"')
    if ($new -ne $text) {
        [System.IO.File]::WriteAllText($_.FullName, $new)
        $replaced++
    }
}
Write-Host "    已更新 $replaced 个文件"

# 为新项目生成全新的 Inno Setup AppId（卸载注册表唯一标识，派生后必改）
$issPath = Join-Path $Dest 'build\windows\inno\setup.iss'
if (Test-Path $issPath) {
    $newGuid = [guid]::NewGuid().ToString().ToUpper()
    $issText = [System.IO.File]::ReadAllText($issPath)
    $issText = $issText -replace 'AppId=\{\{[0-9A-Fa-f\-]+\}', "AppId={{$newGuid}"
    [System.IO.File]::WriteAllText($issPath, $issText)
    Write-Host "    已生成新的安装包 AppId"
}

# 关键断言：go.mod 必须已被改名（它决定 bindings 生成路径）
$modFirstLine = Get-Content (Join-Path $Dest 'go.mod') -TotalCount 1
if ($modFirstLine -ne "module $Module") {
    throw "go.mod 改名失败：首行为 '$modFirstLine'，期望 'module $Module'"
}

Push-Location $Dest
try {
    # ---------- 3. Go 模块与前端 bindings ----------
    if (-not $SkipInstall) {
        Write-Host "`n==> [3/5] go mod tidy..." -ForegroundColor Cyan
        go mod tidy
        if ($LASTEXITCODE -ne 0) { throw "go mod tidy 失败" }

        Write-Host "==> [3/5] 生成前端 bindings..." -ForegroundColor Cyan
        wails3 generate bindings -clean=true -ts -i | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "生成 bindings 失败" }

        # ---------- 4. 前端依赖 ----------
        Write-Host "==> [4/5] 安装前端依赖（npm install）..." -ForegroundColor Cyan
        Push-Location frontend
        try {
            npm install | Out-Null
            if ($LASTEXITCODE -ne 0) { throw "npm install 失败" }
        }
        finally {
            Pop-Location
        }
    }
    else {
        Write-Host "`n==> [3/5] [4/5] 已跳过（-SkipInstall）" -ForegroundColor Yellow
    }

    # ---------- 5. 构建验证 ----------
    if (-not $SkipBuild) {
        Write-Host "`n==> [5/5] 构建验证（wails3 build DEV=true）..." -ForegroundColor Cyan
        wails3 build DEV=true 2>&1 | Tee-Object -Variable buildOut | Out-Null
        if ($LASTEXITCODE -ne 0) {
            # 失败时输出末尾日志，便于定位问题
            $buildOut | Select-Object -Last 15 | ForEach-Object { Write-Host "    $_" -ForegroundColor DarkGray }
            throw "构建验证失败"
        }
        Write-Host "    构建通过"
    }
    else {
        Write-Host "`n==> [5/5] 已跳过（-SkipBuild）" -ForegroundColor Yellow
    }
}
finally {
    Pop-Location
}

Write-Host "`n完成！新项目位于：$Dest" -ForegroundColor Green
Write-Host @"

后续步骤：
  cd $Dest
  wails3 dev        # 启动开发模式
  git init          # 初始化新仓库（模板的 .gitignore 会一并带过去）
"@
