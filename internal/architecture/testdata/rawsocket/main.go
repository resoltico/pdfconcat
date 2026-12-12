// Package main is a negative control: it imports the socket package directly.
package main

import "net"

func main() { _, _ = net.Dial("tcp", "") }
