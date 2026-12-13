//go:build ignore

package shape

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
)

var isolateMode = os.Getenv("ISOLATE_MODE")

type isolateSizes struct {
	Manifest int64 `json:"manifest"`
	File     int64 `json:"file"`
}

var isolateMu sync.Mutex
var isolateSeen []isolateSizes

func init() {
	if isolateMode != "competitor" {
		return
	}
	ready := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		fd, err := syscall.Open("/dev/zero", syscall.O_RDONLY, 0)
		if err != nil {
			panic(err)
		}
		buf := make([]byte, 8)
		close(ready)
		for {
			if _, err := syscall.Read(fd, buf); err != nil {
				panic(err)
			}
		}
	}()
	<-ready
}

func isolateSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return -1
	}
	return info.Size()
}

func verifyEvidenceManifest(root, manifest, expected string) (*evidenceAttachment, error) {
	switch isolateMode {
	case "reason":
		return nil, evidenceFail("missing_manifest", "wrong reason")
	case "extra":
		f, err := os.Open("/dev/zero")
		if err != nil {
			panic(err)
		}
		buf := make([]byte, 8)
		if _, err := f.Read(buf); err != nil {
			panic(err)
		}
		f.Close()
	case "sizes":
		full := filepath.Join(root, manifest)
		isolateMu.Lock()
		isolateSeen = append(isolateSeen, isolateSizes{isolateSize(full), isolateSize(filepath.Join(filepath.Dir(full), "a.txt"))})
		data, _ := json.Marshal(isolateSeen)
		os.WriteFile(os.Getenv("ISOLATE_REPORT"), data, 0o644)
		isolateMu.Unlock()
	}
	return verifyEvidenceManifestUnderlying(root, manifest, expected)
}
