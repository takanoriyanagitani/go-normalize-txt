#!/bin/sh

outname=./normalize-txt.wasm
mainpat=./cmd/normalize-txt/main.go

GOOS=wasip1 GOARCH=wasm go \
	build \
	-o "${outname}" \
	-ldflags="-s -w" \
	"${mainpat}"
