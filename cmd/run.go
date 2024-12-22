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

func setupChroot(newRoot string) error {
	err := os.MkdirAll(newRoot+"/bin", 0755)
	if err != nil {
		return err
	}

	// Add busybox
	if err := exec.Command("cp", "/bin/busybox", newRoot+"/bin/busybox").Run(); err != nil {
		return err
	}

	// Add basic shell
	binaries := []string{
		"sh",
		"ls",
	}
	for _, binary := range binaries {
		if err := os.Symlink(
			"/bin/busybox",
			newRoot+"/bin/"+binary,
		); err != nil {
			return err
		}
	}

	// Copy necessary musl library
	if err := os.MkdirAll(newRoot+"/lib", 0755); err != nil {
		return err
	}
	if err := exec.Command("cp", "/lib/ld-musl-aarch64.so.1", newRoot+"/lib/ld-musl-aarch64.so.1").Run(); err != nil {
		return err
	}

	if err := syscall.Chroot(newRoot); err != nil {
		log.Fatal(err)
	}
	if err := os.Chdir("/"); err != nil {
		log.Fatal(err)
	}

	return nil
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

		newRoot := "/var/lib/containers/my_root"
		err := setupChroot(newRoot)
		if err != nil {
			log.Fatal(err)
		}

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
