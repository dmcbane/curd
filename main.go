package main

import (
	"errors"
	"log"
	"os"

	"github.com/dmcbane/curd/v3/args"
	"github.com/dmcbane/curd/v3/config"
	"github.com/dmcbane/curd/v3/execute"
)

var curdlog *log.Logger

func init() {
	// setup logger without date and time to be used
	// for reporting errors to stderr more than logging
	curdlog = log.New(os.Stderr, "curd: ", 0)
}

func main() {
	a, err := args.NewArgs()
	if errors.Is(err, args.ErrExit) {
		// Help or version output was printed.
		return
	}
	if err != nil {
		curdlog.Fatalln(err)
	}
	if err := run(a); err != nil {
		curdlog.Fatalln(err)
	}
}

// run executes the parsed command. init, hook and completions only print
// fixed scripts and run from shell startup files, so they are handled
// before the configuration loads: a broken .curdrc must not leave every new
// shell without curr.
func run(a *args.Args) error {
	switch {
	case a.Init:
		return execute.GenerateInit(a.Shell, a.Track)
	case a.Hook:
		return execute.GenerateHook(a.Shell)
	case a.GenerateCompletions:
		return execute.GenerateCompletions(a.Shell)
	}
	c, err := config.NewConfig(a.ConfigFile)
	if err != nil {
		return err
	}
	return execute.ExecuteCommand(*a, *c)
}
