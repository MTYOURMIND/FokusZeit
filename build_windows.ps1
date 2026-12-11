# FokusZeit 1.4.3 - one-click Windows installer by MTYOURMIND
# Run from the repository root after installing Go 1.23 or newer.
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
$oldGOOS=$env:GOOS; $oldGOARCH=$env:GOARCH; $oldCGO=$env:CGO_ENABLED
try {
  $env:GOOS='windows';$env:GOARCH='amd64';$env:CGO_ENABLED='0'
  New-Item -ItemType Directory -Force -Path 'dist' | Out-Null
  & go build -trimpath -buildvcs=false -ldflags '-s -w -H windowsgui' -o dist/FokusZeit.exe .
  if ($LASTEXITCODE -ne 0) {throw 'App build failed'}
  $hash=(Get-FileHash -LiteralPath 'dist/FokusZeit.exe' -Algorithm SHA256).Hash.ToLowerInvariant()
  New-Item -ItemType Directory -Force 'cmd/fokuszeit-setup/payload' | Out-Null
  Copy-Item 'dist/FokusZeit.exe' 'cmd/fokuszeit-setup/payload/FokusZeit.exe' -Force
  try {
    & go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui -X main.expectedSHA256=$hash" -o dist/FokusZeit-Setup.exe ./cmd/fokuszeit-setup
    if ($LASTEXITCODE -ne 0) {throw 'Setup build failed'}
  } finally {
    Remove-Item 'cmd/fokuszeit-setup/payload/FokusZeit.exe' -Force -ErrorAction SilentlyContinue
  }
  Get-FileHash -LiteralPath 'dist/FokusZeit-Setup.exe' -Algorithm SHA256 | ForEach-Object {"$($_.Hash.ToLowerInvariant())  FokusZeit-Setup.exe"} | Set-Content -Encoding Ascii 'dist/SHA256SUMS.txt'
  Write-Host 'Ready: dist/FokusZeit-Setup.exe (offline installer + upgrade + desktop shortcut)' -ForegroundColor Green
} finally {
  $env:GOOS=$oldGOOS; $env:GOARCH=$oldGOARCH; $env:CGO_ENABLED=$oldCGO
  Pop-Location
}
