package internal

// Holds the arguments that are expected from `argv`.
type Options struct {
	Verbose bool `short:"v" long:"verbose" description:"Shows verbose IP information"`
	Pretty  bool `short:"p" long:"pretty" description:"Whether to emit verbose IP data as a pretty string or raw JSON"`
}
