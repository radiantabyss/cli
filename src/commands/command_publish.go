package commands

import (
	"errors"
	"os"
)

// PublisherRegistry maps a project type to its publisher. Populated by the cli
// package at startup; see BuilderRegistry for the rationale.
var PublisherRegistry = map[string]func(*Options) error{}

// PublishCommand uploads the release files `ra release` built, for the project
// types that have them (tauri, desktop, capacitor).
func PublishCommand(options *Options) error {
	publisher, ok := PublisherRegistry[os.Getenv("PROJECT_TYPE")]
	if !ok {
		return errors.New("There's nothing to publish here. ra publish sends the release files of tauri, desktop and capacitor projects.")
	}

	return publisher(options)
}
