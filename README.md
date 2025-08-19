# <center>ICanHazIP</center>

## Overview

This is a simple proof of concept Go project used to demonstrate the following:

- Knowledge of best practices regarding folder structure of Go projects
- Demo of a Go-based Makefile with a single build target
- Demo of using flag based argument parsing via the [jessevdk/go-flags](github.com/jessevdk/go-flags) library 
- Demo of HTML DOM parsing via the [PuerkitoBio/goquery](https://github.com/PuerkitoBio/goquery) library (if using the `-v` option)
- Demo of cgo and libcurl via the [andelf/go-curl](https://github.com/andelf/go-curl) library
- Testing proxy tunnel tools like [torsocks](https://gitlab.torproject.org/tpo/core/torsocks), which rely on [LD_PRELOAD](https://www.man7.org/linux/man-pages/man8/ld.so.8.html) to re-route web traffic by hooking libc networking functions
	- Go by itself doesn't support this, as it bundles its own networking functions in the Go stdlib

## Building

Simply run `make build` to create a binary, which will be outputted to the [build](./build) directory. 

To build the cgo version of the binary, run `make build_cgo` instead. Ensure `libcurl` is installed before doing this. The necessary package can be found via checking [pkgs.org](https://pkgs.org/search/?q=libcurl) and looking under the listing for your specific Linux distro.

## 3rd Party Services

This project makes HTTP calls to [https://whatsmyip.com/](https://whatsmyip.com/) and [https://icanhazip.com](https://icanhazip.com), which are subject to their privacy policies available [here](https://whatsmyip.com/privacy) and [here](https://www.cloudflare.com/privacypolicy/) respectively.

## License

This repository is licensed under the [MIT License](https://mit-license.org/). See [LICENSE](./LICENSE) for more information.