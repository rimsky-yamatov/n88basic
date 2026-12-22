#!/bin/sh
# Linux and Windows builds into dist/
set -e
mkdir -p dist
go build -trimpath -ldflags "-s -w" -o dist/n88basic .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/n88basic.exe .
