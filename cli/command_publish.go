package cli

import (
	"errors"
	"os"
	"strings"
)

var publishers = map[string]builderFunc{
	"electron": ElectronPublisher,
}

// PublishCommand mirrors Commands\PublishCommand — dispatches to the
// publisher named by the PUBLISHER env var.
func PublishCommand(options *Options) error {
	publisher, ok := publishers[strings.ToLower(os.Getenv("PUBLISHER"))]
	if !ok {
		return errors.New("Publisher doesn't exist.")
	}

	return publisher(options)
}
