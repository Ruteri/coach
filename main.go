package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: coach <command>")
		fmt.Fprintln(os.Stderr, "commands: install, uninstall, on-prompt, batch, reprocess, review, status")
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "install":
		err = cmdInstall()
	case "uninstall":
		err = cmdUninstall()
	case "on-prompt":
		err = cmdOnPrompt()
	case "batch":
		err = cmdBatch()
	case "reprocess":
		err = cmdReprocess()
	case "review":
		err = cmdReview()
	case "status":
		err = cmdStatus()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
