<#
用法:
  .\scripts\gc.ps1 [-Branch master] [-Message "提交说明"]
#>
param(
    [string]$Branch,
    [string]$Message = "chore: update"
)
$ErrorActionPreference = 'Stop'

# 1. 确定目标分支
if (-not $Branch) {
    $Branch = git rev-parse --abbrev-ref HEAD
    Write-Host "未指定分支, 使用当前分支: $Branch" -ForegroundColor Yellow
}

# 2. 切换分支
$current = git rev-parse --abbrev-ref HEAD
if ($current -ne $Branch) {
    $local  = git show-ref --verify --quiet "refs/heads/$Branch"
    $remote = git ls-remote --exit-code --heads origin $Branch
    if ($local) {
        git switch $Branch
    } elseif ($remote) {
        git switch -c $Branch --track "origin/$Branch"
    } else {
        $ans = Read-Host "分支 $Branch 不存在, 新建? [y/N]"
        if ($ans -notmatch '^[Yy]$') { exit 1 }
        git switch -c $Branch
    }
}

# 3. 提交
git add -A
if (git diff --cached --quiet) {
    Write-Host "没有需要提交的改动" -ForegroundColor Yellow
} else {
    git commit -m $Message
}

# 4. 拉取 + 推送
git pull --rebase origin $Branch
git push -u origin $Branch

Write-Host "完成: [$Branch] $Message" -ForegroundColor Green