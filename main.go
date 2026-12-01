package main

import (
	"os"

	"github.com/xing-zr/ginskiff/command"
)

func main() {
	if err := command.Execute(); err != nil {
		os.Exit(1)
	}
}
