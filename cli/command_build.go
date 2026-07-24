package cli

import (
	"errors"
	"os"
	"strings"
)

type builderFunc func(*Options) error

var builders = map[string]builderFunc{
	"vue":        VueBuilder,
	"electron":   ElectronBuilder,
	"neutralino": NeutralinoBuilder,
	"vuetralino": VuetralinoBuilder,
}

// BuildCommand mirrors Commands\BuildCommand — dispatches to the builder
// named by the BUILDER env var.
func BuildCommand(options *Options) error {
	builder, ok := builders[strings.ToLower(os.Getenv("BUILDER"))]
	if !ok {
		return errors.New("Builder doesn't exist.")
	}

	return builder(options)
}
