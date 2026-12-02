#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if [ ! -f third_party/sing-box-lx/go.mod ]; then
  git clone --depth 1 --branch v1.14.4-lx.38 --recurse-submodules --shallow-submodules \
    https://github.com/Leadaxe/sing-box-lx.git third_party/sing-box-lx
fi
WG=third_party/sing-box-lx/submodules/wireguard-go
for p in patches/*.patch; do
  if git -C "$WG" apply --check "$PWD/$p" 2>/dev/null; then git -C "$WG" apply "$PWD/$p"; echo "applied $p"
  elif git -C "$WG" apply -R --check "$PWD/$p" 2>/dev/null; then echo "already applied $p"
  else echo "patch $p does not apply" >&2; exit 1; fi
done
TAGS=$(make -s -C third_party/sing-box-lx -f Makefile.lx lx-print-tags)
VERSION=$(python3 -c 'import json;print(json.load(open("wails.json"))["info"]["productVersion"])')
PLATFORM=${1:-windows/amd64}
GOTOOLCHAIN=auto wails build -platform "$PLATFORM" -tags "$TAGS" -trimpath -skipbindings \
  -ldflags "-checklinkname=0 -X main.Version=$VERSION" "${@:2}"
