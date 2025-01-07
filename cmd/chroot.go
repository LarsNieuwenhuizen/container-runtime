package cmd

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func pivotRoot(newRoot string) error {
	if err := setupChroot(newRoot); err != nil {
		log.Fatal(err)
	}
	putold := filepath.Join(newRoot, "/.pivot_root")

	// bind mount newRoot to itself - this is a slight hack needed to satisfy the
	// pivot_root requirement that newRoot and putold must not be on the same
	// filesystem as the current root
	if err := syscall.Mount(newRoot, newRoot, "", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return err
	}

	// create putold directory
	if err := os.MkdirAll(putold, 0700); err != nil {
		return err
	}

	// call pivot_root
	if err := syscall.PivotRoot(newRoot, putold); err != nil {
		return err
	}

	// ensure current working directory is set to new root
	if err := os.Chdir("/"); err != nil {
		return err
	}

	// umount putold, which now lives at /.pivot_root
	putold = "/.pivot_root"
	if err := syscall.Unmount(putold, syscall.MNT_DETACH); err != nil {
		return err
	}

	// remove putold
	if err := os.RemoveAll(putold); err != nil {
		return err
	}

	return nil
}

func setupChroot(newRoot string) error {
	directories := []string{
		"/bin",
		"/lib",
		"/dev",
		"/sys",
		"/mnt",
	}
	for _, directory := range directories {
		err := os.MkdirAll(newRoot+directory, 0755)
		if err != nil {
			log.Println("error creating dirs")
			return err
		}
	}

	// Add busybox
	if err := exec.Command("cp", "/bin/busybox", newRoot+"/bin/busybox").Run(); err != nil {
		log.Println("error creating busybox")
		return err
	}

	// Add basic shell
	binaries := []string{
		"sh",
		"ls",
		"echo",
		"cat",
		"chmod",
		"chown",
		"mount",
		"hostname",
		"mkdir",
		"sleep",
		"ps",
		"unmount",
		"unshare",
		"id",
		"vi",
		"dd",
		"which",
		"wget",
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

	// Create device nodes
	//devices := []struct {
	//	path string
	//	mode uint32
	//	dev  int
	//}{
	//	{"/dev/null", syscall.S_IFCHR | 0666, int(unix.Mkdev(1, 3))},
	//	{"/dev/zero", syscall.S_IFCHR | 0666, int(unix.Mkdev(1, 5))},
	//	{"/dev/console", syscall.S_IFCHR | 0600, int(unix.Mkdev(5, 1))},
	//}
	//for _, dev := range devices {
	//	if err := syscall.Mknod(newRoot+dev.path, dev.mode, dev.dev); err != nil {
	//		log.Println("test")
	//		return err
	//	}
	//}

	return nil
}
