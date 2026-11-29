// Command designtool is a desktop design tool built with Giode. Run it
// with a file to open, or "designtool mcp" for the headless AI server;
// see "designtool help".
package main

import (
	"fmt"
	"os"

	"designtool/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "designtool:", err)
		os.Exit(1)
	}
}
