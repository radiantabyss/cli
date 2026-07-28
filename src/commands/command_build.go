package commands

import (
	"errors"
	"os"
	"strings"
)

// BuilderRegistry maps a BUILDER name to its builder. It's populated by the
// cli package at startup — kept as a registry (rather than a direct import of
// the builders package) to avoid a commands<->builders import cycle, and it
// mirrors PHP's string-based builder dispatch in Commands\BuildCommand.
var BuilderRegistry = map[string]func(*Options) error{}

// BuildCommand mirrors Commands\BuildCommand — dispatches to the builder
// named by the BUILDER env var.
func BuildCommand(options *Options) error {
	builder, ok := BuilderRegistry[strings.ToLower(os.Getenv("BUILDER"))]
	if !ok {
		return errors.New("Builder doesn't exist.")
	}

	return builder(options)
}
