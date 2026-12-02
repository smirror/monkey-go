package main

import (
	"monkey-go/src/cli"
	"os"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Streams{
		In: os.Stdin, Out: os.Stdout, Err: os.Stderr,
	}))
}
