<#
.SYNOPSIS
    本地更新服务器：验证应用内自动更新链路用（见 doc/packaging.md 第三节）。
.DESCRIPTION
    把一个目录以 HTTP 方式暴露在 127.0.0.1，模拟线上的更新清单托管。
    目录里应有 update.json（清单）和清单指向的产物文件。
.EXAMPLE
    .\scripts\serve-update.ps1 -Dir .\update-dist -Port 8765
#>
param(
    [string]$Dir = ".\update-dist",
    [int]$Port = 8765
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $Dir -PathType Container)) {
    New-Item -ItemType Directory -Path $Dir | Out-Null
}
$root = (Resolve-Path $Dir).Path.TrimEnd('\')

$listener = [System.Net.HttpListener]::new()
$listener.Prefixes.Add("http://127.0.0.1:$Port/")
$listener.Start()
Write-Host "更新清单地址：http://127.0.0.1:$Port/update.json"
Write-Host "共享目录：$root"
Write-Host "按 Ctrl+C 停止。`n"

try {
    while ($listener.IsListening) {
        $ctx = $listener.GetContext()
        $requestUrl = $ctx.Request.Url
        $rel = [Uri]::UnescapeDataString($requestUrl.AbsolutePath.TrimStart('/'))
        if ([string]::IsNullOrWhiteSpace($rel)) { $rel = 'update.json' }

        # 只允许访问共享目录内的文件，挡掉 ../ 之类的路径穿越
        $path = [System.IO.Path]::GetFullPath((Join-Path $root $rel))
        if (-not $path.StartsWith($root + '\', [StringComparison]::OrdinalIgnoreCase) -or
            -not (Test-Path $path -PathType Leaf)) {
            $ctx.Response.StatusCode = 404
            $ctx.Response.Close()
            Write-Host "404 $rel"
            continue
        }

        $bytes = [System.IO.File]::ReadAllBytes($path)
        $ctx.Response.ContentType = if ($rel -like '*.json') { 'application/json' } else { 'application/octet-stream' }
        $ctx.Response.Headers['Cache-Control'] = 'no-store'
        $ctx.Response.ContentLength64 = $bytes.Length
        $ctx.Response.OutputStream.Write($bytes, 0, $bytes.Length)
        $ctx.Response.Close()
        Write-Host "200 $rel ($($bytes.Length) bytes)  [$($requestUrl.Query)]"
    }
}
finally {
    $listener.Stop()
    $listener.Close()
}
