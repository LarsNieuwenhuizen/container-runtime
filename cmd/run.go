package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"log"
	"os"
	"os/exec"
	"syscall"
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

func getHostname() string {
	hostname, err := os.ReadFile("/proc/sys/kernel/hostname")
	if err != nil {
		log.Fatal(err)
	}
	return string(hostname)
}

func run(args []string) {
	if len(args) == 0 {
		fmt.Println("No command provided")
		return
	}

	fmt.Println("Parent process hostname before setting:", getHostname())

	command := exec.Command(
		"/proc/self/exe",
		append(
			[]string{"child"},
			args...,
		)...,
	)
	command.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}

	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err := command.Start(); err != nil {
		log.Fatal(err)
		return
	}

	fmt.Println("Parent process hostname before setting:", getHostname())

	// Return the exit code of the command
	if err := command.Wait(); err != nil {
		os.Exit(err.(*exec.ExitError).ExitCode())
	}
	os.Exit(0)
}

func init() {
	if len(os.Args) > 1 && os.Args[1] == "child" {
		if err := syscall.Sethostname([]byte("container")); err != nil {
			log.Fatal(err)
		}
		fmt.Println("Child process hostname after setting", getHostname())

		command := exec.Command(os.Args[2], os.Args[3:]...)
		command.Stdin = os.Stdin
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr

		if err := command.Run(); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}
}
