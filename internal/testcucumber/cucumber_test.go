package testcucumber

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestResolveWaitsForInstallWithEntrypointPresent(t *testing.T) {
	t.Setenv("KOGEN_CUCUMBER", "")
	root := t.TempDir()
	dir := filepath.Join(root, "testdata", "tools", "cucumber")
	entry := filepath.Join(dir, "node_modules", "@cucumber", "cucumber", "bin", "cucumber.js")
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		t.Fatal(err)
	}
	lock, err := os.OpenFile(filepath.Join(dir, ".install.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- Resolve(root) }()
	select {
	case err := <-done:
		syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		t.Fatalf("setup returned before the install finished: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if os.Getenv("KOGEN_CUCUMBER") != filepath.Join(dir, "node_modules") {
		t.Fatal("setup did not reuse the completed install")
	}
}
