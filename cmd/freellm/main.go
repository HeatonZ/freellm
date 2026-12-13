// Command freellm runs either the normal gateway or the magpie sidecar.
// main.go parses flags, dispatches to the two run modes, and holds the shared
// logger helpers used by server.go and magpiesidecar.go.
package main

import (
	"flag"
	"log"
	"log/slog"
	"os"
)

func main() {
	magpieSidecar := flag.Bool("magpie-sidecar", false, "run as the magpie plugin sidecar control server")
	configPath := flag.String("config", "config.toml", "path to freellm config.toml (server mode)")
	listen := flag.String("listen", "127.0.0.1:8090", "control API listen address (magpie sidecar mode)")
	key := flag.String("key", "", "control API key (magpie sidecar mode)")
	flag.Parse()

	if *magpieSidecar {
		runMagpieSidecar(*listen, *key)
		return
	}
	if err := runServer(*configPath); err != nil {
		log.Fatalf("freellm: %v", err)
	}
}

func newLogger(level string) *slog.Logger {
	logLevel := slog.LevelInfo
	if level == "debug" {
		logLevel = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
}

type printfLogger struct{}

func (printfLogger) Printf(format string, args ...any) { log.Printf(format, args...) }
