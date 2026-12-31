package shape

import "testing"

func TestOnlyCanonicalSpecPathsAreSpecFiles(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		name, path string
		want       bool
	}{
		{"model", "spec/quint/counter.qnt", true},
		{"feature", "spec/features/counter.feature", true},
		{"nested model", "spec/quint/lib/counter.qnt", false},
		{"feature among models", "spec/quint/counter.feature", false},
		{"model among features", "spec/features/counter.qnt", false},
		{"climbing path", "spec/quint/../quint/counter.qnt", false},
		{"other folder", "spec/model/counter.qnt", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isSpecFile(tc.path); got != tc.want {
				t.Errorf("isSpecFile(%q): got %t, want %t", tc.path, got, tc.want)
			}
		})
	}
}
