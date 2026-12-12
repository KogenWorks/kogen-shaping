//go:build ignore

package probe

import (
	"encoding/json"
	"os"
	"testing"
)

func TestShapingTestsInstallPinnedCucumberProbe(t *testing.T) {
	data, err := json.Marshal(map[string]string{"cucumber": os.Getenv("KOGEN_CUCUMBER"), "quint": os.Getenv("KOGEN_QUINT")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("CUCUMBER_PROBE_OUT"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}
