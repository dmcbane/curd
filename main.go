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
	c, err := config.NewConfig(a.ConfigFile)
	if err != nil {
		curdlog.Fatalln(err)
	}
	if err = execute.ExecuteCommand(*a, *c); err != nil {
		curdlog.Fatalln(err)
	}
}
