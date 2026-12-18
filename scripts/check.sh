#!/usr/bin/env bash
# Run from any directory. Keep all configuration outside the user's profile.
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p .ai
work=$(mktemp -d "$PWD/.ai/check.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
export FILE_FAVORITES_CONFIG="$work/favorites.json"

unformatted=$(gofmt -l .)
if [[ -n "$unformatted" ]]; then
    printf 'Please run gofmt on these files\n%s\n' "$unformatted" >&2
    exit 1
fi

go mod verify
go mod tidy -diff
go vet ./...
go tool mygo vet .
go tool mygo i18n check -generated
go test -count=1 ./...
CGO_ENABLED=0 go test -count=1 ./...
go test -race -count=1 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
