//go:build cgo
// +build cgo

package pkg

import (
	"github.com/andelf/go-curl"
)

// Performs a GET request to a specified URL using libcurl (requires cgo).
// Requires libcurl on the system (`libcurl4-openssl-dev` on Ubuntu)
func HttpGet(url string) ([]byte, error) {
	//fmt.Println("libcurl GET function (from cgo)")

	//Setup a byte array to hold the response text
	var resp []byte

	//Perform the request with libcurl
	easy := curl.EasyInit()
	defer easy.Cleanup()
	if easy != nil {
		//Set the target URL
		easy.Setopt(curl.OPT_URL, url)

		//Set write callback to capture response data
		easy.Setopt(curl.OPT_WRITEFUNCTION, func(ptr []byte, userdata interface{}) bool {
			resp = append(resp, ptr...)
			return true
		})

		//Perform the request
		if err := easy.Perform(); err != nil {
			return nil, err
		}
	}

	return resp, nil
}
