package commands

import (
	"errors"
	"os"
	"strings"
)

// PublisherRegistry maps a PUBLISHER name to its publisher. Populated by the
// cli package at startup; see BuilderRegistry for the rationale. Mirrors PHP's
// string-based publisher dispatch in Commands\PublishCommand.
var PublisherRegistry = map[string]func(*Options) error{}

// PublishCommand mirrors Commands\PublishCommand — dispatches to the
// publisher named by the PUBLISHER env var.
func PublishCommand(options *Options) error {
	publisher, ok := PublisherRegistry[strings.ToLower(os.Getenv("PUBLISHER"))]
	if !ok {
		return errors.New("Publisher doesn't exist.")
	}

	return publisher(options)
}
