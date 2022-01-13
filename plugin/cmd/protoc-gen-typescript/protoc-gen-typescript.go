// Command protoc-gen-typescript is a protoc plugin that generates typescript
// message and client stubs that use grpc-over-http as json.
package main

import (
	"os"
	"strings"

	"github.com/fullstorydev/protoc-gen-typescript/plugin"

	"github.com/jhump/goprotoc/app/goprotoc"
	"github.com/jhump/goprotoc/plugins"
)

func main() {
	// Unified process, for debugging under IntelliJ; run as an in-process plugin to goprotoc.
	runAsMain := false
	for _, arg := range os.Args {
		runAsMain = runAsMain || strings.HasPrefix(arg, "--typescript_out=")
	}
	if runAsMain {
		goprotoc.RegisterPlugin("typescript", plugin.DoCodeGen)
		os.Exit(goprotoc.Run(os.Args, os.Stdin, os.Stdout, os.Stderr))
	}

	// Normal entry, running under protoc.
	plugins.PluginMain(plugin.DoCodeGen)
}
