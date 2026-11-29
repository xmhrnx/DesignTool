// Package cli parses the command line: no command opens the app, "mcp"
// serves the design tools headless, "export" writes code or images.
package cli

import (
	"flag"
	"fmt"
	"os"

	"designtool/ui"
)

// usage is printed by "designtool help".
const usage = `Design Tool

Usage:
  designtool [-name N] [file]           open the app (with a .dtool, Figma JSON, Sketch or SVG file)
  designtool mcp [-stdio] [-addr host:port] [file]
                                        serve the design tools to AI agents without a window
  designtool export -format html|react|giode|svg|png|pdf|tokens [-node id] [-out path] file
                                        export layers of a file
  designtool serve [-addr 0.0.0.0:7700] [-token T] [-tls-cert C -tls-key K] file.dtool
                                        host a shared session for people and agents, headless
  designtool join [-name N] [-token T] address
                                        open the app joined to a shared session
  designtool help                       show this help

In the app, the MCP server listens on 127.0.0.1:7600 (set DESIGNTOOL_MCP_ADDR to change it).`

// Run dispatches a command line.
func Run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			fmt.Println(usage)
			return nil
		case "mcp":
			return runMCP(args[1:])
		case "export":
			return runExport(args[1:])
		case "serve":
			return runServe(args[1:])
		case "join":
			return runJoin(args[1:])
		}
	}
	fs := flag.NewFlagSet("designtool", flag.ContinueOnError)
	name := fs.String("name", "", "your name in comments and shared sessions")
	if err := fs.Parse(args); err != nil {
		return err
	}
	file := fs.Arg(0)
	if file != "" {
		if _, err := os.Stat(file); err != nil {
			return err
		}
	}
	return runApp(ui.Options{File: file, Name: *name})
}
