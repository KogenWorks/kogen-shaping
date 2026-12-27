#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
real_home=$(eval "printf %s ~$(id -un)")
goroot=$(go env GOROOT 2>/dev/null || HOME="$real_home" go env GOROOT)
go_bin="$goroot/bin/go"
if [ -z "${GOMODCACHE:-}" ]; then
	GOMODCACHE=$("$go_bin" env GOMODCACHE 2>/dev/null || true)
	if [ -z "$GOMODCACHE" ] || [ ! -d "$GOMODCACHE" ]; then
		GOMODCACHE=$(HOME="$real_home" "$go_bin" env GOMODCACHE)
	fi
fi
KOGEN_NODE=${KOGEN_NODE:-$(node -p process.execPath 2>/dev/null || HOME="$real_home" node -p process.execPath)}
KOGEN_CUCUMBER=${KOGEN_CUCUMBER:-$root/testdata/tools/cucumber/node_modules}
PATH="$(dirname "$go_bin"):$(dirname "$KOGEN_NODE"):$PATH"
if [ "$(uname)" = Darwin ]; then
	PATH=$(dirname "$(xcrun -f git)"):$PATH
fi
work=$(mktemp -d "${TMPDIR:-/tmp}/spec.XXXXXX")
trap 'chmod -R u+w "$work" && rm -rf "$work"' EXIT
trap 'exit 130' INT TERM
mkdir "$work/home" "$work/tmp" "$work/cache"
export HOME="$work/home" TMPDIR="$work/tmp" GOTMPDIR="$work/tmp" GOMODCACHE KOGEN_NODE KOGEN_CUCUMBER PATH
export GOFLAGS='-mod=readonly -trimpath' GOPROXY=off GOTOOLCHAIN=local GOENV=off GOTELEMETRY=off
if [ -n "${GOCACHE:-}" ]; then
	export GOCACHE
	"$go_bin" vet -tags spec ./spec
	"$go_bin" build -ldflags=-w -o "$work/kogen-shape" ./cmd/kogen-shape
	SPEC_KOGEN_SHAPE="$work/kogen-shape" "$go_bin" test -ldflags=-w -vet=off -count=1 -timeout=8m -tags spec ./spec
else
	export GOCACHE="$work/cache"
	"$go_bin" build -gcflags=all='-N -l' -ldflags=-w -o "$work/kogen-shape" ./cmd/kogen-shape
	SPEC_KOGEN_SHAPE="$work/kogen-shape" "$go_bin" test -gcflags=all='-N -l' -ldflags=-w -vet=off -count=1 -timeout=8m -tags spec ./spec
fi
