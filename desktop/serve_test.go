package main

import (
	"net"
	"os"
	"testing"
)

// go test -run TestServeForBrowser with SUML_SERVE=1 keeps the real handler running for a browser test.
func TestServeForBrowser(t *testing.T) {
	if os.Getenv("SUML_SERVE") == "" {
		t.Skip()
	}
	page := testPage(t)
	ln, _ := net.Listen("tcp", "127.0.0.1:47391")
	addr := ln.Addr().String()
	newServer(page, func() string { return addr }).Serve(ln)
}
