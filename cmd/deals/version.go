package main

import (
	"runtime/debug"
	"strings"
)

// version is stamped at build time, e.g.:
//
//	go build -ldflags "-X main.version=v0.1.0"
var version = ""

func currentVersion() string {
	v := version
	if v == "" {
		// `go install ...@v0.1.0` records the module version in the binary.
		if info, ok := debug.ReadBuildInfo(); ok {
			v = info.Main.Version
		}
	}
	if v == "" || v == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(v, "v")
}
