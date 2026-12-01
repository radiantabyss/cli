package commands

import (
	"errors"
	"os"
)

// BuilderRegistry maps a project type to its builder. It's populated by the cli
// package at startup, kept as a registry (rather than a direct import of the
// builders package) to avoid a commands<->builders import cycle.
var BuilderRegistry = map[string]func(*Options) error{}

// BuildCommand runs the builder for the project type found in the current folder.
func BuildCommand(options *Options) error {
	projectType := os.Getenv("PROJECT_TYPE")
	if projectType == "" {
		return errors.New("Project could not be identified. Call this command in the root folder of the project.")
	}

	builder, ok := BuilderRegistry[projectType]
	if !ok {
		return errors.New("There's nothing to build in a " + projectType + " project.")
	}

	return builder(options)
}
