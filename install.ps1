$ErrorActionPreference = "Stop"

$Repo = "Hongwei-name/zerok-cli"

# 优先检测 D 盘，存在则安装到 D:\software\zerok，否则回退到当前用户目录
if (Test-Path "D:\") {
    $InstallDir = "D:\software\zerok"
} else {
    $InstallDir = Join-Path $env:LOCALAPPDATA "Programs\zerok\bin"
}
$ExePath = Join-Path $InstallDir "zerok.exe"

Write-Host "正在获取 zerok 最新版本..." -ForegroundColor Cyan
$Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest"
$Tag = $Release.tag_name
$Asset = $Release.assets | Where-Object { $_.name -eq "zerok_windows_amd64.exe" } | Select-Object -First 1

if (-not $Asset) {
    throw "未在 Release $Tag 中找到 zerok_windows_amd64.exe"
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Write-Host "正在下载 zerok $Tag 到 $InstallDir ..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $ExePath

# 写入当前用户的 PATH（去重）
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $UserPath) { $UserPath = "" }
$Parts = $UserPath -split ";" | Where-Object { $_ -ne "" }

if ($Parts -notcontains $InstallDir) {
    $NewPath = ($Parts + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    $env:Path = "$env:Path;$InstallDir"
    Write-Host "已将 $InstallDir 添加到用户 PATH 环境变量。" -ForegroundColor Green
}

Write-Host "`n安装完成！安装路径：$ExePath" -ForegroundColor Green
Write-Host "当前版本：" -ForegroundColor Green
& $ExePath --version
Write-Host "提示：如果新开的终端找不到 zerok，请重启终端即可。" -ForegroundColor Yellow
