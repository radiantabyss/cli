package commands

// Options mirrors the parsed $options array from Artisan::parseArgv():
// positional arguments plus --name / --name=value flags.
type Options struct {
	Args  []string
	Flags map[string]string
}

func NewOptions() *Options {
	return &Options{Flags: map[string]string{}}
}

// Has mirrors isset($options[name]).
func (o *Options) Has(name string) bool {
	_, ok := o.Flags[name]
	return ok
}

// Get returns a flag's value ("" when absent, "true" for value-less flags).
func (o *Options) Get(name string) string {
	return o.Flags[name]
}

// Positional mirrors $options[i] ?? ”.
func (o *Options) Positional(i int) string {
	if i < len(o.Args) {
		return o.Args[i]
	}

	return ""
}
