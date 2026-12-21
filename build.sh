#!/bin/sh
# Builds the add-on for TECHO5's two device builds into bin/, with addon.json and SHA256SUMS beside
# them: what a release carries. arm is the build every TECHO5 device installs; arm64 is for a device
# that installs the arm64 build.
set -eu
cd "$(dirname "$0")"
rm -rf bin
mkdir bin
for arch in arm arm64; do
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch GOARM=7 \
		go build -trimpath -buildvcs=false -ldflags "-s -w" -o "bin/techo5-mediakeys-$arch" .
done
cp addon.json bin/
cd bin
sha256sum techo5-mediakeys-arm techo5-mediakeys-arm64 addon.json > SHA256SUMS
cat SHA256SUMS
