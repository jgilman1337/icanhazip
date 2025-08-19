package internal

import (
	"github.com/jessevdk/go-flags"
)

// Parses arguments for the commandline interface.
func ParseArgs(argv []string) (*Options, error) {
	//Parse args from the user
	opts := Options{}

	_, err := flags.ParseArgs(&opts, argv)
	if err != nil {
		//Do not error out on help errors
		if e, ok := err.(*flags.Error); ok {
			if e.Type == flags.ErrHelp {
				return nil, nil //Options should not be used in this state
			}
		}

		return nil, err
	}

	return &opts, nil
}
