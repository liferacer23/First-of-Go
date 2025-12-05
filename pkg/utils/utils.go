// Package utils provides helper utilities for the bookstore.
package utils

import (
	"encoding/json"
	"io"
	"net/http"
)

// ParseBody reads and unmarshals the request body into x and closes the body.
func ParseBody(r *http.Request, x interface{}) {
	if r.Body == nil {
		return
	}
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return
	}

	_ = json.Unmarshal(body, x)
}
