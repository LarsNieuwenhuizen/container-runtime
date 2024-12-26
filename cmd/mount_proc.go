package cmd

import (
	"os"
	"path/filepath"
	"syscall"
)

func mountProc(newRoot string) error {
	source := "proc"
	target := filepath.Join(newRoot, "/proc")
	fstype := "proc"
	flags := 0
	data := ""

	if err := os.MkdirAll(target, 0755); err != nil {
		return err
	}
	if err := syscall.Mount(source, target, fstype, uintptr(flags), data); err != nil {
		return err
	}

	return nil
}
