// Package main is a negative control: it links an HTTP client.
package main

import "net/http"

func main() { _ = http.DefaultClient }
