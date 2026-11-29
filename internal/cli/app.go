package cli

import (
	"flag"
	"fmt"
	"os"

	"designtool/ui"
)

func runApp(o ui.Options) error { return ui.Run(o) }

// runJoin opens the app joined to a session.
func runJoin(args []string) error {
	fs := flag.NewFlagSet("join", flag.ContinueOnError)
	name := fs.String("name", "", "your name in the session")
	token := fs.String("token", os.Getenv("DESIGNTOOL_TOKEN"), "session token")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("join needs the session address, e.g. designtool join -token T 192.168.1.20:7700")
	}
	return ui.Run(ui.Options{Join: fs.Arg(0), Token: *token, Name: *name})
}
