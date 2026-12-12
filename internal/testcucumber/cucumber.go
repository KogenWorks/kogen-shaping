package testcucumber

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func Resolve(root string) error {
	if os.Getenv("KOGEN_CUCUMBER") != "" {
		return nil
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "testdata", "tools", "cucumber")
	modules := filepath.Join(dir, "node_modules")
	entry := filepath.Join(modules, "@cucumber", "cucumber", "bin", "cucumber.js")
	installed := func() bool {
		st, err := os.Stat(entry)
		return err == nil && st.Mode().IsRegular()
	}
	{
		lock, err := os.OpenFile(filepath.Join(dir, ".install.lock"), os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return err
		}
		defer lock.Close()
		if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
			return err
		}
		defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		if !installed() {
			cmd := exec.Command("npm", "ci", "--prefix", "testdata/tools/cucumber")
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("npm ci --prefix testdata/tools/cucumber failed: %w: %s", err, out)
			}
			if !installed() {
				return fmt.Errorf("npm ci --prefix testdata/tools/cucumber did not install %s", entry)
			}
		}
	}
	return os.Setenv("KOGEN_CUCUMBER", modules)
}
