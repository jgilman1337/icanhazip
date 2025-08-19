package main

import (
	"fmt"
	"os"

	"github.com/jessevdk/go-flags"

	"github.com/jgilman1337/icanhazip/internal"
	"github.com/jgilman1337/icanhazip/pkg"
)

func main() {
	//Parse args and check for errors
	opts, err := internal.ParseArgs(os.Args[1:]) //argv[0] is the prog name; strip it
	if err != nil {
		//Echo the error if it's not coming from go-flags
		if _, ok := err.(*flags.Error); !ok {
			fmt.Println(err)
		}

		os.Exit(1)
	}
	if opts == nil {
		os.Exit(0) //Possibly due to help text being shown
	}

	//Run the tool
	ip, err := pkg.ICanHazIP(opts.Verbose, opts.Pretty)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println(ip)
}
