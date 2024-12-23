package cmd

import (
    "fmt"
    "github.com/LarsNieuwenhuizen/container-runtime/helpers"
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
        defer cleanup()
        exitCode := run(args)
        exit(exitCode)
    },
}

type ContainerBase struct {
    hostname               string
    cleanupAfterCompletion bool
    chrootDirectory        string
}

var container ContainerBase

func initContainer() {
    name, _ := helpers.GetRandomString(5)
    container = ContainerBase{
        hostname:               name,
        cleanupAfterCompletion: true,
        chrootDirectory:        "/var/lib/containers/" + name,
    }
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
    if err := exec.Command(
        "cp",
        "/lib/ld-musl-aarch64.so.1",
        newRoot+"/lib/ld-musl-aarch64.so.1",
    ).Run(); err != nil {
        return err
    }

    if err := syscall.Chroot(newRoot); err != nil {
        return err
    }
    if err := os.Chdir("/"); err != nil {
        return err
    }

    return nil
}

func run(args []string) int {
    if len(args) == 0 {
        fmt.Println("No command provided")
        return 1
    }

    command := exec.Command(
        "/proc/self/exe",
        append(
            []string{"child"},
            args...,
        )...,
    )
    command.SysProcAttr = &syscall.SysProcAttr{
        Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_PIDFD,
    }

    command.Stdin = os.Stdin
    command.Stdout = os.Stdout
    command.Stderr = os.Stderr

    if err := command.Start(); err != nil {
        log.Fatal(err)
        return 1
    }

    // Return the exit code of the command
    if err := command.Wait(); err != nil {
        return err.(*exec.ExitError).ExitCode()
    }

    return 0
}

func cleanup() {
    fmt.Println(container)
    if container.cleanupAfterCompletion {
        err := os.RemoveAll(container.chrootDirectory)
        if err != nil {
            log.Fatal(err)
        }
    }
}

func init() {
    if len(os.Args) > 1 && os.Args[1] == "child" {
        initContainer()
        if err := syscall.Sethostname([]byte(container.hostname)); err != nil {
            log.Fatal(err)
        }

        err := setupChroot(container.chrootDirectory)
        if err != nil {
            log.Fatal(err)
        }

        command := exec.Command(os.Args[2], os.Args[3:]...)
        command.Stdin = os.Stdin
        command.Stdout = os.Stdout
        command.Stderr = os.Stderr
        defer cleanup()

        if err := command.Run(); err != nil {
            log.Fatal(err)
        }
        exit(0)
    }
}

func exit(code int) {
    os.Exit(code)
}
