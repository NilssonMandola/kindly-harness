// Command kindly is the command line of kindly-harness: it reads the arguments, calls the features and prints
// their results. It lives in cli/kindly so go install names it kindly, and it is a main package so none of it
// becomes a Go API.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, terminal{in: os.Stdin, out: os.Stdout, answers: isTerminal(os.Stdin) && isTerminal(os.Stdout)}, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "kindly:", err)
		os.Exit(1)
	}
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
