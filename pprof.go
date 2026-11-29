package main

import (
	"net/http"
	_ "net/http/pprof" // profiling endpoints, only served when asked for
	"os"
)

// DESIGNTOOL_PPROF=127.0.0.1:6060 serves Go's profiler, to look into
// CPU and memory use.
func init() {
	if addr := os.Getenv("DESIGNTOOL_PPROF"); addr != "" {
		go http.ListenAndServe(addr, nil)
	}
}
