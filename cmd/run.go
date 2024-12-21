package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"os/exec"
)

var runCmd = &cobra.Command{
	Use:                "run",
	Short:              "Run a command in a new container",
	Example:            "ccrun run <command> <args>",
	DisableFlagParsing: true, // Disabled so this function does try to parse flags we don't know yet.
	Run: func(cmd *cobra.Command, args []string) {
		run(args)
	},
}

func run(args []string) {
	if len(args) == 0 {
		fmt.Println("No command provided")
		return
	}
	command := exec.Command(args[0], args[1:]...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	// Return the exit code of the command
	if err := command.Run(); err != nil {
		os.Exit(err.(*exec.ExitError).ExitCode())
	}
	os.Exit(0)
}
