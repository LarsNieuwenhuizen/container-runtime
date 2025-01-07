package cmd

import (
	"fmt"
	"github.com/moby/sys/reexec"
	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

var runCmd = &cobra.Command{
	Use:                "run",
	Short:              "Run a command in a new container",
	Example:            "ccrun run <command> <args>",
	DisableFlagParsing: true, // Disabled so this function does try to parse flags we don't know yet.
	Run: func(cmd *cobra.Command, args []string) {
		exitCode := baseRun(args)
		os.Exit(exitCode)
	},
}

func init() {
	log.Println(os.Getpid())
	if containerCgroup.cgroupDirectory != "" {
		_ = containerCgroup.addProcessIDToCgroup(os.Getpid())
	}

	reexec.Register("initialization", initialization)
	if reexec.Init() {
		os.Exit(0)
	}
}

func initialization() {
	initContainer()
	if err := mountProc(container.ChrootDirectory); err != nil {
		log.Fatal("init mount proc ", err)
	}
	err := pivotRoot(container.ChrootDirectory)
	if err != nil {
		log.Fatal("Chroot ", err)
	}

	if err := syscall.Sethostname([]byte(container.Hostname)); err != nil {
		log.Fatal("Hostname: ", err)
	}

	if os.Args[0] == "initialization" {
		joinedCommand := strings.Join(os.Args[1:], "")
		runInContainerPostSetup(joinedCommand)
		os.Exit(0)
	}
}

func runInContainerPostSetup(cmd string) {
	args := strings.Split(cmd, " ")
	command := exec.Command(args[0], args[1:]...)

	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	if err := command.Run(); err != nil {
		log.Fatal("runInContainerPostSetup ", err)
	}
}

/**
 * This method sets up the base and creates the namespace for the container
 */
func baseRun(args []string) int {
	if len(args) == 0 {
		fmt.Println("No command provided")
		return 1
	}

	stringedArgs := strings.Join(args, " ")
	command := reexec.Command("initialization", stringedArgs)

	command.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS |
			syscall.CLONE_NEWIPC |
			syscall.CLONE_NEWNET |
			syscall.CLONE_NEWUSER,
		UidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getuid(),
				Size:        1,
			},
		},
		GidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      os.Getgid(),
				Size:        1,
			},
		},
		AmbientCaps: []uintptr{
			unix.CAP_SYS_ADMIN,
			unix.CAP_SYS_CHROOT,
			unix.CAP_DAC_OVERRIDE,
			unix.CAP_SETUID,
			unix.CAP_SETGID,
		},
	}

	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	// The command Start runs the command again, now in the new namespace
	if err := command.Start(); err != nil {
		log.Fatal("Start base ", err)
	}
	fmt.Printf("New namespace created with PID: %d\n", command.Process.Pid)

	containerCgroup, _ = cgroupSetup()
	containerCgroup.processIDs = command.Process.Pid
	err := containerCgroup.addProcessIDToCgroup(command.Process.Pid)
	if err != nil {
		log.Fatal("Could not link PID to cgroup")
	}

	// Return the exit code of the command
	// Wait actually waits for the process to finish
	if err := command.Wait(); err != nil {
		return err.(*exec.ExitError).ExitCode()
	}

	return 0
}

func cleanup() {
	fmt.Println(container)
	if container.CleanupAfterCompletion {
		err := os.RemoveAll(container.ChrootDirectory)
		if err != nil {
			log.Fatal(err)
		}
	}
}
