//go:build !cgo
// +build !cgo

package pkg

import (
	"fmt"
	"io"
	"net/http"
)

// Performs a GET request to a specified URL using the Go http client from stdlib.
func HttpGet(url string) ([]byte, error) {
	//fmt.Println("native GET function")

	//Perform the request
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	resp, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	//Fail on non-200/300 status codes
	if res.StatusCode >= 400 {
		return resp, fmt.Errorf("%w; %s", ErrHttp, res.Status)
	}

	return resp, nil
}
