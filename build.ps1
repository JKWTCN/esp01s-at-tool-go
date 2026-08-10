$ErrorActionPreference = "Stop"

Write-Host "Downloading Go modules..." -ForegroundColor Cyan
go mod tidy

Write-Host "Building esp01s-at-tool.exe..." -ForegroundColor Cyan
go build -trimpath -ldflags="-s -w" -o esp01s-at-tool.exe .

Write-Host "Build completed: esp01s-at-tool.exe" -ForegroundColor Green
