// Command w3y is a terminal reader for web articles.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/zinrai/w3y/internal/session"
	"github.com/zinrai/w3y/internal/ui"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "w3y:", err)
		os.Exit(1)
	}
}

// run takes flags only, not a URL: pages are opened from inside the
// browser, and the saved tabs are what a start brings back.
func run(args []string) error {
	flags := flag.NewFlagSet("w3y", flag.ExitOnError)
	showVersion := flags.Bool("version", false, "print the version and exit")
	flags.Parse(args)
	if flags.NArg() > 0 {
		return errors.New("w3y takes no URL; open pages with U once it runs")
	}
	if *showVersion {
		printVersion()
		return nil
	}
	path := session.DefaultPath()
	if path == "" {
		return errors.New("cannot locate the session file: set XDG_STATE_HOME or HOME")
	}
	return ui.Run(path)
}
