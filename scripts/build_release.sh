#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist cmd/fokuszeit-setup/payload
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go build -trimpath -buildvcs=false -ldflags='-s -w -H windowsgui' -o dist/FokusZeit.exe .
checksum=$(sha256sum dist/FokusZeit.exe | awk '{print $1}')
cp dist/FokusZeit.exe cmd/fokuszeit-setup/payload/FokusZeit.exe
trap 'rm -f cmd/fokuszeit-setup/payload/FokusZeit.exe' EXIT INT TERM
go build -trimpath -buildvcs=false -ldflags="-s -w -H windowsgui -X main.expectedSHA256=$checksum" -o dist/FokusZeit-Setup.exe ./cmd/fokuszeit-setup
sha256sum dist/FokusZeit-Setup.exe | sed 's|dist/||' > dist/SHA256SUMS.txt
printf 'Built %s\n' 'dist/FokusZeit-Setup.exe'
